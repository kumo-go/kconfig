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
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/kumo-go/kconfig/identity"
	"github.com/kumo-go/status"
)

const (
	defaultLocalFileInterval = 10 * time.Second
	minLocalFileInterval     = 500 * time.Millisecond
)

// PeriodLocalObserver observes configuration changes in a local file
// by periodically checking its content.
type PeriodLocalObserver struct {
	mu sync.RWMutex

	worker *worker

	path     string
	interval time.Duration

	observed     string
	version      int
	initialized  bool
	bootstrapped bool

	running bool
	cancel  context.CancelFunc
	done    chan struct{}
}

// NewPeriodLocalObserver creates a periodic local file observer.
func NewPeriodLocalObserver() *PeriodLocalObserver {
	return &PeriodLocalObserver{
		worker: newWorker(),
	}
}

// Bootstrap retrieves the initial configuration content from a local file.
//
// It records the source location and polling interval but does not commit
// the returned content. The caller must parse the content and call
// ApplyStandard after successful parsing.
func (o *PeriodLocalObserver) Bootstrap(option Option) (string, status.Status) {
	if option.Identity.Url.Type != identity.LocalFileType {
		return "", status.InvalidArgumentErrorf(
			"periodic local file observer requires a local file identity",
		)
	}

	path, st := localFilePath(option.Identity.Url)
	if !st.Ok() {
		return "", st
	}

	interval := option.Interval
	if interval <= 0 {
		interval = defaultLocalFileInterval
	} else if interval < minLocalFileInterval {
		return "", status.InvalidArgumentErrorf(
			"polling interval must be at least %s",
			minLocalFileInterval,
		)
	}

	content, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", status.NotFoundWrap(
				"configuration file does not exist",
				err,
			)
		}

		return "", status.InternalWrap(
			"failed to read configuration file",
			err,
		)
	}

	o.mu.Lock()
	defer o.mu.Unlock()

	if o.bootstrapped {
		return "", status.FailedPreconditionErrorf(
			"observer has already been bootstrapped",
		)
	}

	o.path = path
	o.interval = interval
	o.observed = string(content)
	o.bootstrapped = true

	return string(content), status.OkStatus()
}

// Standard returns the currently committed configuration content.
func (o *PeriodLocalObserver) Standard() string {
	return o.worker.getStandard()
}

// ApplyStandard commits a configuration update using compare-and-swap.
func (o *PeriodLocalObserver) ApplyStandard(item Item) status.Status {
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

// Start starts periodically checking the local configuration file.
func (o *PeriodLocalObserver) Start(receiver Receiver) status.Status {
	if receiver == nil {
		return status.InvalidArgumentErrorf(
			"configuration receiver must not be nil",
		)
	}

	o.mu.Lock()

	if !o.bootstrapped {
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

	if o.done != nil {
		o.mu.Unlock()
		return status.FailedPreconditionErrorf(
			"observer is already running or stopping",
		)
	}

	// Reconcile observed content with the last successfully committed
	// configuration. This also allows skipped events to be detected
	// after a Stop/Start cycle.
	o.observed = o.worker.getStandard()

	if st := o.worker.start(receiver); !st.Ok() {
		o.mu.Unlock()
		return st
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})

	o.cancel = cancel
	o.done = done
	o.running = true

	path := o.path
	interval := o.interval

	o.mu.Unlock()

	go o.watch(ctx, done, path, interval)

	return status.OkStatus()
}

// Stop stops periodically checking the local configuration file.
//
// It disables the observer and worker without destroying either routine.
// A subsequent Start resumes observation.
func (o *PeriodLocalObserver) Stop() status.Status {
	o.mu.Lock()

	if o.done == nil {
		o.mu.Unlock()
		return status.OkStatus()
	}

	o.running = false
	cancel := o.cancel
	done := o.done

	o.mu.Unlock()

	cancel()
	o.worker.stop()

	<-done

	o.mu.Lock()
	if o.done == done {
		o.cancel = nil
		o.done = nil
	}
	o.mu.Unlock()

	return status.OkStatus()
}

func (o *PeriodLocalObserver) watch(
	ctx context.Context,
	done chan struct{},
	path string,
	interval time.Duration,
) {
	defer close(done)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// Check once immediately to detect changes between Bootstrap and Start.
	o.poll(path)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			o.poll(path)
		}
	}
}

func (o *PeriodLocalObserver) poll(path string) {
	content, err := os.ReadFile(path)
	if err != nil {
		// Retry on the next polling cycle.
		return
	}

	newConfig := string(content)

	o.mu.Lock()

	if !o.running || newConfig == o.observed {
		o.mu.Unlock()
		return
	}

	o.version++
	item := Item{
		Standard:  o.observed,
		NewConfig: newConfig,
		Version:   o.version,
	}

	o.mu.Unlock()

	if !o.worker.enqueue(item).Ok() {
		return
	}

	o.mu.Lock()
	o.observed = newConfig
	o.mu.Unlock()
}

func localFilePath(uri identity.Uri) (string, status.Status) {
	if uri.Type != identity.LocalFileType {
		return "", status.InvalidArgumentErrorf(
			"unsupported URI type for local file observer",
		)
	}

	path := uri.Path
	if path == "" {
		return "", status.InvalidArgumentErrorf(
			"local configuration file path must not be empty",
		)
	}

	if uri.Host != "" {
		// A file URI with a host represents a UNC/network path.
		if runtime.GOOS == "windows" {
			path = `\\` + uri.Host + `\` +
				strings.TrimLeft(filepath.FromSlash(path), `\/`)
		} else {
			path = "//" + uri.Host + "/" +
				strings.TrimLeft(filepath.ToSlash(path), "/")
		}
	} else {
		// Windows file URIs commonly use /C:/path.
		if runtime.GOOS == "windows" &&
			len(path) >= 3 &&
			path[0] == '/' &&
			path[2] == ':' {
			path = path[1:]
		}

		path = filepath.FromSlash(path)
	}

	if path == "" {
		return "", status.InvalidArgumentErrorf(
			"local configuration file path must not be empty",
		)
	}

	return filepath.Clean(path), status.OkStatus()
}
