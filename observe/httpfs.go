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
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/kumo-go/kconfig/identity"
	"github.com/kumo-go/status"
)

const (
	httpDefaultInterval = 10 * time.Second
	httpMinInterval     = 500 * time.Millisecond
	httpDefaultTimeout  = 10 * time.Second
	httpMinTLSVersion   = tls.VersionTLS12
)

// HTTPObserver observes configuration changes from an HTTP endpoint.
type HTTPObserver struct {
	mu     sync.RWMutex
	pollMu sync.Mutex

	worker *worker

	client   *http.Client
	url      string
	headers  http.Header
	username string
	password string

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

// NewHTTPObserver creates an HTTP observer.
func NewHTTPObserver() *HTTPObserver {
	return &HTTPObserver{
		worker: newWorker(),
	}
}

// Bootstrap retrieves the initial configuration content from HTTP.
//
// Bootstrap does not commit the returned content. The caller must parse
// the content and call ApplyStandard after successful parsing.
func (o *HTTPObserver) Bootstrap(option Option) (string, status.Status) {
	uri := option.Identity.Url
	if err := uri.Normalize(); err != nil {
		return "", status.InvalidArgumentWrap(
			"invalid HTTP configuration URI",
			err,
		)
	}

	if uri.Type != identity.HTTPType && uri.Type != identity.HTTPSType {
		return "", status.InvalidArgumentErrorf(
			"HTTP observer requires an HTTP or HTTPS identity",
		)
	}

	requestURL, err := buildHTTPURL(uri)
	if err != nil {
		return "", status.InvalidArgumentWrap(
			"invalid HTTP configuration URL",
			err,
		)
	}

	client, err := newHTTPClient(option.HTTP, uri.Type)
	if err != nil {
		return "", status.InvalidArgumentWrap(
			"invalid HTTP client configuration",
			err,
		)
	}

	timeout := option.HTTP.Timeout
	if timeout <= 0 {
		timeout = httpDefaultTimeout
	}

	var username, password string
	if uri.Userinfo != nil {
		username = uri.Userinfo.Username()
		password, _ = uri.Userinfo.Password()
	}

	interval := option.Interval
	if interval <= 0 {
		interval = httpDefaultInterval
	} else if interval < httpMinInterval {
		interval = httpMinInterval
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	content, st := fetchHTTP(
		ctx,
		client,
		requestURL,
		option.HTTP.Headers,
		username,
		password,
	)
	if !st.Ok() {
		client.CloseIdleConnections()
		return "", st
	}

	o.mu.Lock()
	defer o.mu.Unlock()

	if o.running || o.done != nil {
		client.CloseIdleConnections()
		return "", status.FailedPreconditionErrorf(
			"cannot bootstrap while observation is running",
		)
	}

	if o.bootstrapped {
		client.CloseIdleConnections()
		return "", status.FailedPreconditionErrorf(
			"observer has already been bootstrapped",
		)
	}

	o.client = client
	o.url = requestURL
	o.headers = option.HTTP.Headers.Clone()
	o.username = username
	o.password = password
	o.interval = interval
	o.timeout = timeout

	o.observed = content
	o.version = 0
	o.bootstrapped = true

	return content, status.OkStatus()
}

// Standard returns the currently committed configuration content.
func (o *HTTPObserver) Standard() string {
	return o.worker.getStandard()
}

// ApplyStandard commits a configuration update.
func (o *HTTPObserver) ApplyStandard(item Item) status.Status {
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

// Start starts periodically fetching the HTTP configuration.
func (o *HTTPObserver) Start(receiver Receiver) status.Status {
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

	// Reconcile the source with the last successfully committed content.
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
// The HTTP client and worker routine are retained so that Start can
// be called again.
func (o *HTTPObserver) Stop() status.Status {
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

func (o *HTTPObserver) run(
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

func (o *HTTPObserver) poll(ctx context.Context) {
	o.pollMu.Lock()
	defer o.pollMu.Unlock()

	o.mu.RLock()

	if !o.running {
		o.mu.RUnlock()
		return
	}

	client := o.client
	requestURL := o.url
	headers := o.headers.Clone()
	username := o.username
	password := o.password
	observed := o.observed
	timeout := o.timeout

	o.mu.RUnlock()

	requestCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	content, st := fetchHTTP(
		requestCtx,
		client,
		requestURL,
		headers,
		username,
		password,
	)
	if !st.Ok() {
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

	// The worker is responsible for invoking Receiver and committing
	// Standard after a successful ReceiveItem call.
	if !o.worker.enqueue(item).Ok() {
		return
	}

	o.mu.Lock()
	if o.running && o.observed == observed {
		o.observed = content
	}
	o.mu.Unlock()
}

func fetchHTTP(
	ctx context.Context,
	client *http.Client,
	requestURL string,
	headers http.Header,
	username string,
	password string,
) (string, status.Status) {
	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		requestURL,
		nil,
	)
	if err != nil {
		return "", status.InvalidArgumentWrap(
			"failed to create HTTP request",
			err,
		)
	}

	request.Header = headers.Clone()

	if (username != "" || password != "") &&
		request.Header.Get("Authorization") == "" {
		request.SetBasicAuth(username, password)
	}

	response, err := client.Do(request)
	if err != nil {
		return "", status.InternalWrap(
			"failed to retrieve configuration over HTTP",
			err,
		)
	}
	defer response.Body.Close()

	if response.StatusCode < http.StatusOK ||
		response.StatusCode >= http.StatusMultipleChoices {
		return "", status.InternalWrap(
			fmt.Sprintf(
				"unexpected HTTP response status: %s",
				response.Status,
			),
			fmt.Errorf("HTTP status code: %d", response.StatusCode),
		)
	}

	content, err := io.ReadAll(response.Body)
	if err != nil {
		return "", status.InternalWrap(
			"failed to read HTTP response body",
			err,
		)
	}

	return string(content), status.OkStatus()
}

func buildHTTPURL(uri identity.Uri) (string, error) {
	scheme := strings.ToLower(uri.Scheme)

	switch uri.Type {
	case identity.HTTPType:
		if scheme != "http" {
			return "", fmt.Errorf(
				"HTTP identity requires http scheme, got %q",
				uri.Scheme,
			)
		}

	case identity.HTTPSType:
		if scheme != "https" {
			return "", fmt.Errorf(
				"HTTPS identity requires https scheme, got %q",
				uri.Scheme,
			)
		}

	default:
		return "", fmt.Errorf(
			"unsupported URI type: %d",
			uri.Type,
		)
	}

	if uri.Host == "" {
		return "", fmt.Errorf("HTTP host must not be empty")
	}

	if uri.Port < 0 || uri.Port > 65535 {
		return "", fmt.Errorf("invalid HTTP port: %d", uri.Port)
	}

	if uri.Fragment != "" {
		return "", fmt.Errorf("HTTP URL fragment is not supported")
	}

	host := strings.Trim(uri.Host, "[]")

	if strings.Contains(host, ":") && uri.Port == 0 {
		// IPv6 address without an explicit port.
		host = "[" + host + "]"
	} else if uri.Port > 0 {
		host = net.JoinHostPort(host, strconv.Itoa(uri.Port))
	}

	u := url.URL{
		Scheme:   scheme,
		Host:     host,
		Path:     uri.KeyPath,
		RawQuery: uri.RawQuery,
	}

	return u.String(), nil
}

func newHTTPClient(
	option HTTPOption,
	uriType identity.UriType,
) (*http.Client, error) {
	if uriType != identity.HTTPType && uriType != identity.HTTPSType {
		return nil, fmt.Errorf("unsupported HTTP URI type: %d", uriType)
	}

	if uriType == identity.HTTPType && option.TLS != nil {
		return nil, fmt.Errorf(
			"TLS configuration is not allowed for HTTP",
		)
	}

	var client http.Client

	if option.Client != nil {
		client = *option.Client
	} else {
		client.Transport = http.DefaultTransport.(*http.Transport).Clone()
	}

	if option.Timeout > 0 {
		client.Timeout = option.Timeout
	} else if client.Timeout <= 0 {
		client.Timeout = httpDefaultTimeout
	}

	if uriType == identity.HTTPSType {
		var transport *http.Transport

		switch current := client.Transport.(type) {
		case nil:
			transport = http.DefaultTransport.(*http.Transport).Clone()

		case *http.Transport:
			transport = current.Clone()

		default:
			if option.TLS != nil {
				return nil, fmt.Errorf(
					"TLS configuration cannot be applied to custom RoundTripper",
				)
			}

			// A custom RoundTripper owns its own TLS behavior.
			return &client, nil
		}

		var tlsConfig *tls.Config

		if option.TLS != nil {
			tlsConfig = option.TLS.Clone()
		} else if transport.TLSClientConfig != nil {
			tlsConfig = transport.TLSClientConfig.Clone()
		} else {
			tlsConfig = &tls.Config{}
		}

		if tlsConfig.MinVersion == 0 {
			tlsConfig.MinVersion = httpMinTLSVersion
		}

		transport.TLSClientConfig = tlsConfig
		client.Transport = transport
	}

	return &client, nil
}
