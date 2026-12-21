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
	"errors"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"

	"github.com/kumo-go/kconfig/identity"
	"github.com/kumo-go/status"
)

const (
	etcdDialTimeout        = 5 * time.Second
	etcdRequestTimeout     = 5 * time.Second
	etcdWatchRetryInterval = time.Second
)

// EtcdObserver observes configuration changes stored in etcd.
type EtcdObserver struct {
	mu sync.RWMutex

	worker *worker

	client   *clientv3.Client
	key      string
	revision int64

	observed     string
	version      int
	initialized  bool
	bootstrapped bool
	running      bool

	cancel context.CancelFunc
	done   chan struct{}
}

// NewEtcdObserver creates an etcd observer.
func NewEtcdObserver() *EtcdObserver {
	return &EtcdObserver{
		worker: newWorker(),
	}
}

// Bootstrap retrieves the initial configuration content from etcd.
//
// Identity specifies the configuration key.
// EndPoints specifies the etcd cluster endpoints.
//
// Bootstrap does not commit the returned content. The caller must parse
// the content and call ApplyStandard after successful parsing.
func (o *EtcdObserver) Bootstrap(option Option) (string, status.Status) {
	uri := option.Identity.Url
	if err := uri.Normalize(); err != nil {
		return "", status.InvalidArgumentWrap(
			"invalid etcd configuration URI",
			err,
		)
	}

	if uri.Type != identity.EtcdType {
		return "", status.InvalidArgumentErrorf(
			"etcd observer requires an etcd identity",
		)
	}

	key := uri.KeyPath
	if key == "" {
		return "", status.InvalidArgumentErrorf(
			"etcd configuration key must not be empty",
		)
	}

	if uri.RawQuery != "" || uri.Fragment != "" {
		return "", status.InvalidArgumentErrorf(
			"etcd configuration URI query and fragment are not supported",
		)
	}

	if len(option.EndPoints) == 0 {
		return "", status.InvalidArgumentErrorf(
			"etcd endpoints must not be empty",
		)
	}

	endpoints := make([]string, 0, len(option.EndPoints))

	for _, endpoint := range option.EndPoints {
		if endpoint.Type != identity.EtcdType {
			return "", status.InvalidArgumentErrorf(
				"all endpoints must be etcd endpoints",
			)
		}

		if endpoint.Host == "" {
			return "", status.InvalidArgumentErrorf(
				"etcd endpoint host must not be empty",
			)
		}

		if endpoint.Port < 1 || endpoint.Port > 65535 {
			return "", status.InvalidArgumentErrorf(
				"invalid etcd endpoint port: %d",
				endpoint.Port,
			)
		}

		endpoints = append(
			endpoints,
			net.JoinHostPort(
				strings.Trim(endpoint.Host, "[]"),
				strconv.Itoa(endpoint.Port),
			),
		)
	}

	config := clientv3.Config{
		Endpoints:   endpoints,
		DialTimeout: etcdDialTimeout,
	}

	// Authentication belongs to the backend endpoint, not the
	// configuration identity URI.
	if userinfo := option.EndPoints[0].Userinfo; userinfo != nil {
		config.Username = userinfo.Username()
		config.Password, _ = userinfo.Password()
	}

	client, err := clientv3.New(config)
	if err != nil {
		return "", status.InternalWrap(
			"failed to create etcd client",
			err,
		)
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		etcdRequestTimeout,
	)
	defer cancel()

	response, err := client.Get(ctx, key)
	if err != nil {
		_ = client.Close()
		return "", status.InternalWrap(
			"failed to retrieve configuration from etcd",
			err,
		)
	}

	if len(response.Kvs) == 0 {
		_ = client.Close()
		return "", status.NotFoundWrap(
			"configuration key does not exist in etcd",
			errors.New("etcd key not found: "+key),
		)
	}

	content := string(response.Kvs[0].Value)

	o.mu.Lock()
	defer o.mu.Unlock()

	if o.running || o.done != nil {
		_ = client.Close()
		return "", status.FailedPreconditionErrorf(
			"cannot bootstrap while observation is running",
		)
	}

	if o.bootstrapped {
		_ = client.Close()
		return "", status.FailedPreconditionErrorf(
			"observer has already been bootstrapped",
		)
	}

	o.client = client
	o.key = key
	o.revision = response.Header.Revision
	o.observed = content
	o.version = 0
	o.bootstrapped = true

	return content, status.OkStatus()
}

// Standard returns the currently committed configuration content.
func (o *EtcdObserver) Standard() string {
	return o.worker.getStandard()
}

// ApplyStandard commits a configuration update using compare-and-swap.
func (o *EtcdObserver) ApplyStandard(item Item) status.Status {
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

// Start starts watching the etcd configuration key.
//
// Watching starts from the revision immediately following Bootstrap,
// ensuring that changes between Bootstrap and Start are not missed.
func (o *EtcdObserver) Start(receiver Receiver) status.Status {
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

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})

	o.cancel = cancel
	o.done = done
	o.running = true

	client := o.client
	key := o.key
	revision := o.revision

	// Reconcile changes that may have been skipped while stopped.
	o.observed = o.worker.getStandard()

	go o.watch(ctx, done, client, key, revision)

	o.mu.Unlock()

	return status.OkStatus()
}

// Stop stops watching and closes the etcd client when one is open.
func (o *EtcdObserver) Stop() status.Status {
	o.mu.Lock()

	client := o.client
	o.client = nil

	if !o.running {
		o.mu.Unlock()
		return closeEtcdClient(client)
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

	return closeEtcdClient(client)
}

func closeEtcdClient(client *clientv3.Client) status.Status {
	if client == nil {
		return status.OkStatus()
	}

	if err := client.Close(); err != nil {
		return status.InternalWrap(
			"failed to close etcd client",
			err,
		)
	}

	return status.OkStatus()
}

func (o *EtcdObserver) watch(
	ctx context.Context,
	done chan struct{},
	client *clientv3.Client,
	key string,
	revision int64,
) {
	defer close(done)

	for {
		if ctx.Err() != nil {
			return
		}

		watchCh := client.Watch(
			ctx,
			key,
			clientv3.WithRev(revision+1),
		)

		restart := false

		for response := range watchCh {
			if ctx.Err() != nil {
				return
			}

			if response.Canceled {
				if response.CompactRevision > 0 {
					newRevision, ok := o.syncCurrent(ctx, client, key)
					if !ok {
						return
					}
					revision = newRevision
				}

				restart = true
				break
			}

			if response.Err() != nil {
				restart = true
				break
			}

			for _, event := range response.Events {
				if ctx.Err() != nil {
					return
				}

				if event.Kv == nil {
					continue
				}

				var newConfig string

				switch event.Type {
				case clientv3.EventTypePut:
					newConfig = string(event.Kv.Value)
				case clientv3.EventTypeDelete:
					newConfig = ""
				default:
					continue
				}

				if !o.enqueue(newConfig) {
					return
				}

				if event.Kv.ModRevision > revision {
					revision = event.Kv.ModRevision
				}
			}

			if response.Header.Revision > revision {
				revision = response.Header.Revision
			}

			o.setRevision(revision)
		}

		if ctx.Err() != nil {
			return
		}

		// A closed watch channel is also restarted.
		_ = restart

		if !waitEtcdRetry(ctx) {
			return
		}
	}
}

// syncCurrent retrieves the latest value after a compacted revision.
func (o *EtcdObserver) syncCurrent(
	ctx context.Context,
	client *clientv3.Client,
	key string,
) (int64, bool) {
	requestCtx, cancel := context.WithTimeout(ctx, etcdRequestTimeout)
	defer cancel()

	response, err := client.Get(requestCtx, key)
	if err != nil {
		return 0, false
	}

	var newConfig string
	if len(response.Kvs) > 0 {
		newConfig = string(response.Kvs[0].Value)
	}

	if !o.enqueue(newConfig) {
		return 0, false
	}

	revision := response.Header.Revision
	o.setRevision(revision)

	return revision, true
}

// enqueue submits a configuration update to the shared worker.
func (o *EtcdObserver) enqueue(newConfig string) bool {
	o.mu.Lock()

	if !o.running {
		o.mu.Unlock()
		return false
	}

	if newConfig == o.observed {
		o.mu.Unlock()
		return true
	}

	o.version++

	item := Item{
		Standard:  o.observed,
		NewConfig: newConfig,
		Version:   o.version,
	}

	o.mu.Unlock()

	if !o.worker.enqueue(item).Ok() {
		return false
	}

	o.mu.Lock()
	o.observed = newConfig
	o.mu.Unlock()

	return true
}

func (o *EtcdObserver) setRevision(revision int64) {
	o.mu.Lock()
	defer o.mu.Unlock()

	if revision > o.revision {
		o.revision = revision
	}
}

func waitEtcdRetry(ctx context.Context) bool {
	timer := time.NewTimer(etcdWatchRetryInterval)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
