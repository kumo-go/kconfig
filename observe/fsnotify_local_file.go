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
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/fsnotify/fsnotify"
	"github.com/kumo-go/kconfig/identity"
	"github.com/kumo-go/status"
)

// LocalFileObserver observes configuration changes in a local file
// using filesystem notifications.
type LocalFileObserver struct {
	mu     sync.RWMutex
	pollMu sync.Mutex

	worker *worker

	path string

	observed string
	version  int

	initialized  bool
	bootstrapped bool
	running      bool

	watcher  *fsnotify.Watcher
	done     chan struct{}
	watchErr error
}

// NewLocalFileObserver creates a filesystem notification observer.
func NewLocalFileObserver() *LocalFileObserver {
	return &LocalFileObserver{
		worker: newWorker(),
	}
}

// Bootstrap retrieves the initial configuration content from a local file.
//
// It records the source location but does not commit the returned content.
// The caller must parse the content and call ApplyStandard after successful
// parsing.
func (o *LocalFileObserver) Bootstrap(option Option) (string, status.Status) {
	if option.Identity.Url.Type != identity.LocalFileType {
		return "", status.InvalidArgumentErrorf(
			"local file observer requires a local file identity",
		)
	}

	path, st := localFilePath(option.Identity.Url)
	if !st.Ok() {
		return "", st
	}

	path, err := filepath.Abs(path)
	if err != nil {
		return "", status.InternalWrap(
			"failed to resolve configuration file path",
			err,
		)
	}
	path = filepath.Clean(path)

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
	o.observed = string(content)
	o.bootstrapped = true

	return string(content), status.OkStatus()
}

// Standard returns the currently committed configuration content.
func (o *LocalFileObserver) Standard() string {
	return o.worker.getStandard()
}

// ApplyStandard commits a configuration update using compare-and-swap.
func (o *LocalFileObserver) ApplyStandard(item Item) status.Status {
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

// Start starts observing filesystem events for the local configuration file.
//
// The observer watches the parent directory rather than the file itself.
// This allows it to detect atomic file replacement operations.
//
// The filesystem watcher and its routine are created only once.
// Subsequent Start calls resume observation.
func (o *LocalFileObserver) Start(receiver Receiver) status.Status {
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

	if o.running {
		o.mu.Unlock()
		return status.FailedPreconditionErrorf(
			"observer is already running",
		)
	}

	if o.watcher == nil {
		watcher, err := fsnotify.NewWatcher()
		if err != nil {
			o.mu.Unlock()
			return status.InternalWrap(
				"failed to create filesystem watcher",
				err,
			)
		}

		dir := filepath.Dir(o.path)
		if err := watcher.Add(dir); err != nil {
			_ = watcher.Close()
			o.mu.Unlock()
			return status.InternalWrap(
				"failed to watch configuration directory",
				err,
			)
		}

		o.watcher = watcher
		o.done = make(chan struct{})

		go o.watch(watcher, o.done)
	}

	// Reconcile the observed content with the last committed content.
	// This detects changes that happened while observation was stopped.
	o.observed = o.worker.getStandard()

	if st := o.worker.start(receiver); !st.Ok() {
		o.mu.Unlock()
		return st
	}

	o.running = true
	o.mu.Unlock()

	// Check immediately after starting or resuming observation.
	o.poll()

	return status.OkStatus()
}

// Stop pauses filesystem event processing.
//
// It does not close the filesystem watcher or stop its routine.
// A subsequent Start resumes observation.
func (o *LocalFileObserver) Stop() status.Status {
	o.mu.Lock()

	if !o.running {
		o.mu.Unlock()
		return status.OkStatus()
	}

	o.running = false

	o.mu.Unlock()

	o.worker.stop()

	return status.OkStatus()
}

func (o *LocalFileObserver) watch(
	watcher *fsnotify.Watcher,
	done chan struct{},
) {
	defer close(done)

	events := watcher.Events
	errors := watcher.Errors

	for events != nil || errors != nil {
		select {
		case event, ok := <-events:
			if !ok {
				events = nil
				continue
			}

			o.mu.RLock()
			running := o.running
			path := o.path
			o.mu.RUnlock()

			if !running {
				continue
			}

			if !sameLocalFilePath(event.Name, path) {
				continue
			}

			if event.Op&(fsnotify.Write|
				fsnotify.Create|
				fsnotify.Rename|
				fsnotify.Remove) == 0 {
				continue
			}

			o.poll()

		case err, ok := <-errors:
			if !ok {
				errors = nil
				continue
			}

			if err != nil {
				o.recordWatchError(err)
			}
		}
	}
}

func (o *LocalFileObserver) poll() {
	o.pollMu.Lock()
	defer o.pollMu.Unlock()

	o.mu.RLock()
	if !o.running {
		o.mu.RUnlock()
		return
	}

	path := o.path
	observed := o.observed
	o.mu.RUnlock()

	content, err := os.ReadFile(path)
	if err != nil {
		// The file may be temporarily unavailable during replacement.
		// A later filesystem event or Start call will retry.
		return
	}

	newConfig := string(content)
	if newConfig == observed {
		return
	}

	o.mu.Lock()

	// Recheck after reading the file.
	if !o.running || o.observed != observed {
		o.mu.Unlock()
		return
	}

	o.version++

	item := Item{
		Standard:  observed,
		NewConfig: newConfig,
		Version:   o.version,
	}

	o.mu.Unlock()

	if st := o.worker.enqueue(item); !st.Ok() {
		return
	}

	o.mu.Lock()
	o.observed = newConfig
	o.mu.Unlock()
}

func (o *LocalFileObserver) recordWatchError(err error) {
	o.mu.Lock()
	defer o.mu.Unlock()

	if o.watchErr == nil {
		o.watchErr = err
	}
}

func sameLocalFilePath(a, b string) bool {
	a, err := filepath.Abs(a)
	if err != nil {
		return false
	}

	b, err = filepath.Abs(b)
	if err != nil {
		return false
	}

	a = filepath.Clean(a)
	b = filepath.Clean(b)

	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}

	return a == b
}
