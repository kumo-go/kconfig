// Copyright © 2014 Steve Francia <spf13@spf13.com>.
//
// Use of this source code is governed by an MIT-style
// license that can be found in the LICENSE file.

package engine

import (
	"fmt"
	"path/filepath"

	"github.com/fsnotify/fsnotify"
	"github.com/kumo-go/status"
)

// OnConfigChange sets the event handler that is called when a config file changes.
func OnConfigChange(run func(in fsnotify.Event)) { v.OnConfigChange(run) }

// OnConfigChange sets the event handler that is called when a config file changes.
func (v *Engine) OnConfigChange(run func(in fsnotify.Event)) {
	v.onConfigChange = run
}

// WatchConfig starts watching a config file for changes.
// The returned status reports startup failures (missing config file,
// watcher creation or directory registration errors) instead of
// terminating the process.
// Calling it again stops the previous watcher before starting a new one.
//
// Concurrent calls are serialized. The call blocks until a previously
// running event loop has exited. Consequently callbacks must never call
// WatchConfig or UnwatchConfig: they run on the event-loop goroutine and
// would wait for their own completion.
func WatchConfig() status.Status { return v.WatchConfig() }

// WatchConfig starts watching a config file for changes.
// The returned status reports startup failures (missing config file,
// watcher creation or directory registration errors) instead of
// terminating the process.
// Calling it again stops the previous watcher before starting a new one.
//
// Concurrent calls are serialized. The call blocks until a previously
// running event loop has exited. Consequently callbacks must never call
// WatchConfig or UnwatchConfig: they run on the event-loop goroutine and
// would wait for their own completion.
func (v *Engine) WatchConfig() status.Status {
	// Serialize start/stop sequences so concurrent starts cannot leak a
	// watcher (both passing the nil check of the previous stop).
	v.watchSeqMu.Lock()
	defer v.watchSeqMu.Unlock()

	// Stop any previous watcher so repeated starts neither leak
	// goroutines nor deliver duplicate events.
	if st := v.unwatchLocked(); !st.Ok() {
		return st
	}

	filename, st := v.getConfigFile()
	if !st.Ok() {
		return st
	}

	configFile := filepath.Clean(filename)
	configDir, _ := filepath.Split(configFile)
	realConfigFile, _ := filepath.EvalSymlinks(filename)

	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return status.InternalWrap(fmt.Sprintf("failed to create watcher: %s", err), err)
	}

	// Register the directory synchronously so startup errors are
	// reported through the returned status.
	if err := watcher.Add(configDir); err != nil {
		_ = watcher.Close()
		return status.InternalWrap(fmt.Sprintf("failed to add watcher: %s", err), err)
	}

	stop := make(chan struct{})

	v.watchMu.Lock()
	v.watcher = watcher
	v.watchStop = stop
	v.watchMu.Unlock()

	v.watchWG.Add(1)
	go v.watchLoop(watcher, stop, filename, configFile, realConfigFile)

	return status.OkStatus()
}

// UnwatchConfig stops the currently running watcher, if any, and releases
// its resources. It is safe to call multiple times; calls without an active
// watcher return OK.
//
// The call blocks until the event-loop goroutine has exited, guaranteeing
// that no callback runs after it returns. The current callback graph has
// no lock cycle risk: manager callbacks acquire the manager lock, while
// UnwatchConfig is only invoked from LoadConfigFile while already holding
// that lock — never from a callback. Callbacks must never call
// UnwatchConfig or WatchConfig directly (see WatchConfig).
func UnwatchConfig() status.Status { return v.UnwatchConfig() }

// UnwatchConfig stops the currently running watcher, if any, and releases
// its resources. It is safe to call multiple times; calls without an active
// watcher return OK.
//
// The call blocks until the event-loop goroutine has exited, guaranteeing
// that no callback runs after it returns.
func (v *Engine) UnwatchConfig() status.Status {
	v.watchSeqMu.Lock()
	defer v.watchSeqMu.Unlock()

	return v.unwatchLocked()
}

// unwatchLocked stops the current watcher without taking the sequence
// lock. The caller must hold watchSeqMu. fsnotify's Close is idempotent,
// so closing the watcher here and again in the event loop's defer is safe.
func (v *Engine) unwatchLocked() status.Status {
	v.watchMu.Lock()
	watcher := v.watcher
	stop := v.watchStop
	v.watcher = nil
	v.watchStop = nil
	v.watchMu.Unlock()

	if watcher == nil || stop == nil {
		return status.OkStatus()
	}

	// Signal the event loop to stop and release fsnotify resources
	// (the OS-level watch handle) immediately. Closing the watcher also
	// closes its Events and Errors channels, unblocking the loop's
	// receives.
	close(stop)
	_ = watcher.Close()

	// Wait for the event loop to drain and exit. It takes no locks, so
	// holding the sequence lock here cannot deadlock — unless a user
	// callback calls back into the watch API, which is documented as
	// unsupported.
	v.watchWG.Wait()

	return status.OkStatus()
}

// watchLoop is the event loop of an active watcher. It owns the watcher
// after startup: on exit it closes the watcher (releasing fsnotify
// resources; the second Close of an already-closed watcher is a no-op)
// and signals watchWG. The loop must not acquire any locks: it is joined
// by unwatchLocked while the sequence lock is held.
func (v *Engine) watchLoop(
	watcher *fsnotify.Watcher,
	stop <-chan struct{},
	filename, configFile, realConfigFile string,
) {
	defer v.watchWG.Done()
	defer watcher.Close()

	for {
		select {
		case <-stop:
			return

		case event, ok := <-watcher.Events:
			if !ok { // 'Events' channel is closed
				return
			}

			currentConfigFile, _ := filepath.EvalSymlinks(filename)
			// we only care about the config file with the following cases:
			// 1 - if the config file was modified or created
			// 2 - if the real path to the config file changed (eg: k8s ConfigMap replacement)
			if (filepath.Clean(event.Name) == configFile &&
				(event.Has(fsnotify.Write) || event.Has(fsnotify.Create))) ||
				(currentConfigFile != "" && currentConfigFile != realConfigFile) {
				realConfigFile = currentConfigFile
				if st := v.ReadInConfig(); !st.Ok() {
					v.logger.Error(fmt.Sprintf("read config file: %s", st))
				}
				if v.onConfigChange != nil {
					v.onConfigChange(event)
				}
			} else if filepath.Clean(event.Name) == configFile && event.Has(fsnotify.Remove) {
				return
			}

		case err, ok := <-watcher.Errors:
			if ok { // 'Errors' channel is not closed
				v.logger.Error(fmt.Sprintf("watcher error: %s", err))
			}
			return
		}
	}
}
