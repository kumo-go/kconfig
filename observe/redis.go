// Copyright (C) 2026 Kumo inc. and its affiliates. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//  http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package observe

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/kumo-go/kconfig/identity"
	"github.com/kumo-go/status"
	"github.com/redis/go-redis/v9"
)

const (
	redisDefaultInterval = 10 * time.Second
	redisMinInterval     = 500 * time.Millisecond
	redisDefaultTimeout  = 10 * time.Second
	redisDefaultPort     = 6379
)

// RedisObserver observes configuration changes from Redis.
type RedisObserver struct {
	mu     sync.RWMutex
	pollMu sync.Mutex

	worker *worker

	client *redis.Client
	key    string

	interval time.Duration
	timeout  time.Duration

	observed     string
	version      int
	initialized  bool
	bootstrapped bool
	running      bool

	cancel context.CancelFunc
	done   chan struct{}
}

// NewRedisObserver creates a Redis observer.
func NewRedisObserver() *RedisObserver {
	return &RedisObserver{
		worker: newWorker(),
	}
}

// Bootstrap retrieves the initial configuration content from Redis.
//
// Bootstrap does not commit the returned content. The caller must parse
// the content and call ApplyStandard after successful parsing.
func (o *RedisObserver) Bootstrap(option Option) (string, status.Status) {

	uri := option.Identity.Url
	if err := uri.Normalize(); err != nil {
		return "", status.InvalidArgumentWrap(
			"invalid Redis configuration URI",
			err,
		)
	}

	if uri.Type != identity.RedisType {
		return "", status.InvalidArgumentErrorf(
			"Redis observer requires a Redis identity",
		)
	}

	if uri.KeyPath == "" {
		return "", status.InvalidArgumentErrorf(
			"Redis configuration key must not be empty",
		)
	}

	if len(option.EndPoints) != 1 {
		return "", status.InvalidArgumentErrorf(
			"Redis observer requires exactly one endpoint",
		)
	}

	endpoint := option.EndPoints[0]

	if endpoint.Scheme != "" &&
		!strings.EqualFold(endpoint.Scheme, "redis") {
		return "", status.InvalidArgumentErrorf(
			"unsupported Redis endpoint scheme: %q",
			endpoint.Scheme,
		)
	}

	if endpoint.Host == "" {
		return "", status.InvalidArgumentErrorf(
			"Redis endpoint host must not be empty",
		)
	}

	if endpoint.Port < 0 || endpoint.Port > 65535 {
		return "", status.InvalidArgumentErrorf(
			"invalid Redis endpoint port: %d",
			endpoint.Port,
		)
	}

	port := endpoint.Port
	if port == 0 {
		port = redisDefaultPort
	}

	addr := net.JoinHostPort(
		strings.Trim(endpoint.Host, "[]"),
		strconv.Itoa(port),
	)

	var username, password string
	if endpoint.Userinfo != nil {
		username = endpoint.Userinfo.Username()
		password, _ = endpoint.Userinfo.Password()
	}

	interval := option.Interval
	if interval <= 0 {
		interval = redisDefaultInterval
	} else if interval < redisMinInterval {
		interval = redisMinInterval
	}

	timeout := redisDefaultTimeout

	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Username: username,
		Password: password,
		DB:       0,
	})

	ctx, cancel := context.WithTimeout(
		context.Background(),
		timeout,
	)
	defer cancel()

	content, err := client.Get(ctx, uri.KeyPath).Result()
	if err != nil {
		client.Close()

		if err == redis.Nil {
			return "", status.FailedPreconditionErrorf(
				"Redis configuration key does not exist: %q",
				uri.KeyPath,
			)
		}

		return "", status.InternalWrap(
			"failed to retrieve configuration from Redis",
			err,
		)
	}

	o.mu.Lock()
	defer o.mu.Unlock()

	if o.running || o.done != nil {
		client.Close()
		return "", status.FailedPreconditionErrorf(
			"cannot bootstrap while observation is running",
		)
	}

	if o.bootstrapped {
		client.Close()
		return "", status.FailedPreconditionErrorf(
			"observer has already been bootstrapped",
		)
	}

	o.client = client
	o.key = uri.KeyPath
	o.interval = interval
	o.timeout = timeout

	o.observed = content
	o.version = 0
	o.bootstrapped = true

	return content, status.OkStatus()
}

// Standard returns the currently committed configuration content.
func (o *RedisObserver) Standard() string {
	return o.worker.getStandard()
}

// ApplyStandard commits a configuration update.
func (o *RedisObserver) ApplyStandard(item Item) status.Status {
	o.mu.RLock()
	bootstrapped := o.bootstrapped
	o.mu.RUnlock()

	if !bootstrapped {
		return status.FailedPreconditionErrorf(
			"observer has not been bootstrapped",
		)
	}

	st := o.worker.applyStandard(item)
	if !st.Ok() {
		return st
	}

	o.mu.Lock()
	o.initialized = true
	o.mu.Unlock()

	return status.OkStatus()
}

// Start starts periodically fetching the Redis configuration.
func (o *RedisObserver) Start(receiver Receiver) status.Status {
	if receiver == nil {
		return status.InvalidArgumentErrorf(
			"configuration receiver must not be nil",
		)
	}

	o.mu.Lock()

	if !o.bootstrapped || o.client == nil {
		o.mu.Unlock()
		return status.FailedPreconditionErrorf(
			"observer has not been bootstrapped",
		)
	}

	if !o.initialized {
		o.mu.Unlock()
		return status.FailedPreconditionErrorf(
			"initial configuration has not been applied",
		)
	}

	if o.running || o.done != nil {
		o.mu.Unlock()
		return status.FailedPreconditionErrorf(
			"observer is already running",
		)
	}

	if st := o.worker.start(receiver); !st.Ok() {
		o.mu.Unlock()
		return st
	}

	// Reconcile Redis with the last successfully committed content.
	o.observed = o.worker.getStandard()

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})

	o.cancel = cancel
	o.done = done
	o.running = true

	o.mu.Unlock()

	go o.run(ctx, done)

	return status.OkStatus()
}

// Stop pauses periodic fetching.
//
// The Redis client and worker routine are retained so that Start can
// be called again.
func (o *RedisObserver) Stop() status.Status {
	o.mu.Lock()

	if !o.running {
		o.mu.Unlock()
		return status.OkStatus()
	}

	o.running = false
	cancel := o.cancel
	done := o.done

	o.mu.Unlock()

	o.worker.stop()

	if cancel != nil {
		cancel()
	}

	<-done

	o.mu.Lock()
	if o.done == done {
		o.cancel = nil
		o.done = nil
	}
	o.mu.Unlock()

	return status.OkStatus()
}

func (o *RedisObserver) run(
	ctx context.Context,
	done chan struct{},
) {
	defer close(done)

	// Fetch immediately so changes between Bootstrap and Start
	// are not missed.
	o.poll(ctx)

	o.mu.RLock()
	interval := o.interval
	o.mu.RUnlock()

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			o.poll(ctx)
		}
	}
}

func (o *RedisObserver) poll(ctx context.Context) {
	o.pollMu.Lock()
	defer o.pollMu.Unlock()

	o.mu.RLock()

	if !o.running {
		o.mu.RUnlock()
		return
	}

	client := o.client
	key := o.key
	observed := o.observed
	timeout := o.timeout

	o.mu.RUnlock()

	requestCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	content, err := client.Get(requestCtx, key).Result()
	if err != nil {
		// A missing key or a temporary Redis failure does not
		// generate a configuration update.
		return
	}

	if content == observed {
		return
	}

	o.mu.Lock()

	if !o.running || o.observed != observed {
		o.mu.Unlock()
		return
	}

	o.version++

	item := Item{
		Standard:  observed,
		NewConfig: content,
		Version:   o.version,
	}

	o.mu.Unlock()

	// The worker invokes Receiver and commits Standard after a
	// successful ReceiveItem call.
	if !o.worker.enqueue(item).Ok() {
		return
	}

	o.mu.Lock()
	if o.running && o.observed == observed {
		o.observed = content
	}
	o.mu.Unlock()
}

// Close releases the Redis client.
//
// Stop only pauses observation. Close should be called when the
// observer will no longer be used.
func (o *RedisObserver) Close() status.Status {
	st := o.Stop()
	if !st.Ok() {
		return st
	}

	o.mu.Lock()
	defer o.mu.Unlock()

	if o.client != nil {
		if err := o.client.Close(); err != nil {
			return status.InternalWrap(
				"failed to close Redis client",
				err,
			)
		}
		o.client = nil
	}

	o.bootstrapped = false
	o.initialized = false
	o.observed = ""
	o.key = ""
	o.version = 0

	return status.OkStatus()
}

// redisEndpointAddress builds the Redis endpoint address.
func redisEndpointAddress(uri identity.Uri) (string, error) {
	if uri.Host == "" {
		return "", fmt.Errorf("Redis endpoint host must not be empty")
	}

	if uri.Port < 0 || uri.Port > 65535 {
		return "", fmt.Errorf("invalid Redis endpoint port: %d", uri.Port)
	}

	port := uri.Port
	if port == 0 {
		port = redisDefaultPort
	}

	return net.JoinHostPort(
		strings.Trim(uri.Host, "[]"),
		strconv.Itoa(port),
	), nil
}
