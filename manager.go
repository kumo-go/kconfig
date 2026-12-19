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
//

package kconfig

import (
	"sync"

	"github.com/kumo-go/status"
)

type ConfigTrigger interface {
	Prefix() string

	OnLoad(biConf Config, loadConf Config, out Config) status.Status
	OnUpdate(onlineConf Config, loadConf Config, out Config) status.Status
}

type ConfigRegistry interface {
	ConfigTriggers() []ConfigTrigger
}

type ConfigCreator func(name string) Config

var (
	GConfig = ConfigManager{
		Creator: NewEngineConfig,
	}
)

type ConfigManager struct {
	mu sync.RWMutex

	BgConfig       Config
	OnlineConfig   Config
	ObservedConfig Config

	ConfigRegistry ConfigRegistry
	Creator        ConfigCreator

	// loadMu serializes complete load operations (stop old watcher,
	// process, start new watcher) so concurrent loads cannot interleave
	// and orphan a watcher. Lock order: loadMu -> mu. Watch callbacks
	// only take mu, so the ordering is deadlock-free.
	loadMu sync.Mutex

	// observeGen is the generation counter of the currently observed
	// configuration file. It is incremented on every (re)load so stale
	// watcher callbacks can detect they belong to an obsolete watcher
	// and must not overwrite newer state. Guarded by mu.
	observeGen uint64
}

// LoadConfigFile loads a configuration file and applies registered triggers.
func (m *ConfigManager) LoadConfigFile(path string) (Config, status.Status) {
	// Serialize the complete load sequence (stop old watcher, process,
	// start new watcher) so concurrent loads cannot interleave: without
	// this, a load running between another load's stop and start would
	// orphan its watcher and reuse its generation number.
	m.loadMu.Lock()
	defer m.loadMu.Unlock()

	// Stop the previous watcher (if any) OUTSIDE the manager lock.
	//
	// Stopping blocks until the old event loop has exited (so no old
	// callback can be in flight). Doing this while holding m.mu would
	// deadlock when an old callback is concurrently waiting for m.mu.
	// The generation counter makes any residual stale callback a no-op.
	if st := m.stopObserve(); !st.Ok() {
		return nil, st
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if path == "" {
		return nil, status.InvalidArgumentErrorf("configuration file path is empty")
	}

	if m.Creator == nil {
		return nil, status.FailedPreconditionErrorf("config creator is not initialized")
	}

	loadConf := m.Creator(path)
	if loadConf == nil {
		return nil, status.InternalErrorf("config creator returned nil")
	}

	if st := loadConf.LoadFile(path); !st.Ok() {
		return nil, st
	}

	m.ObservedConfig = loadConf

	var (
		result Config
		st     status.Status
	)

	if m.OnlineConfig == nil {
		result, st = m.OnLoad(loadConf)
	} else {
		result, st = m.OnChange(loadConf)
	}

	if !st.Ok() {
		// Processing failed: keep the previously valid configuration
		// (OnlineConfig and the observe chain stay untouched).
		return nil, st
	}

	if result == nil {
		return nil, status.InternalErrorf("configuration processing returned nil")
	}

	// File-change callback: registered against the current generation
	// BEFORE starting the watcher so no change can slip in between.
	gen := m.observeGen
	loadConf.OnFileChange(func() {
		m.reloadFromWatch(gen)
	})

	if st := loadConf.Observe(path); !st.Ok() {
		// Starting the new watcher failed: no watcher is running, so
		// clear the observed config to keep manager state coherent.
		m.ObservedConfig = nil
		return nil, st
	}

	m.OnlineConfig = result

	return result, status.OkStatus()
}

// OnLoad processes the initial configuration.
func (m *ConfigManager) OnLoad(loadConf Config) (Config, status.Status) {
	triggers := m.ConfigTriggers()

	if len(triggers) == 0 {
		return cloneConfig(loadConf)
	}

	if m.Creator == nil {
		return nil, status.FailedPreconditionErrorf("config creator is not initialized")
	}

	out := m.Creator("online")
	if out == nil {
		return nil, status.InternalErrorf("config creator returned nil output")
	}

	for _, trigger := range triggers {
		if trigger == nil {
			continue
		}

		if st := trigger.OnLoad(m.BgConfig, loadConf, out); !st.Ok() {
			return nil, st
		}
	}

	return out, status.OkStatus()
}

// OnChange processes a configuration update.
func (m *ConfigManager) OnChange(loadConf Config) (Config, status.Status) {
	triggers := m.ConfigTriggers()

	if len(triggers) == 0 {
		return cloneConfig(loadConf)
	}

	if m.Creator == nil {
		return nil, status.FailedPreconditionErrorf("config creator is not initialized")
	}

	out := m.Creator("online")
	if out == nil {
		return nil, status.InternalErrorf("config creator returned nil output")
	}

	for _, trigger := range triggers {
		if trigger == nil {
			continue
		}

		if st := trigger.OnUpdate(m.OnlineConfig, loadConf, out); !st.Ok() {
			return nil, st
		}
	}

	return out, status.OkStatus()
}

// ConfigTriggers returns the registered triggers.
func (m *ConfigManager) ConfigTriggers() []ConfigTrigger {
	if m.ConfigRegistry == nil {
		return nil
	}

	triggers := m.ConfigRegistry.ConfigTriggers()

	if len(triggers) == 0 {
		return nil
	}

	return triggers
}

// stopObserve stops the watcher of the currently observed configuration
// and invalidates its generation.
//
// It must be called WITHOUT holding m.mu: stopping blocks until the old
// event loop exits, which would deadlock against an in-flight callback
// waiting for m.mu. The generation invalidation happens first (under the
// lock), so any stale callback that slips through afterwards is discarded
// by its generation check.
func (m *ConfigManager) stopObserve() status.Status {
	m.mu.Lock()
	m.observeGen++
	observed := m.ObservedConfig
	m.ObservedConfig = nil
	m.mu.Unlock()

	if observed == nil {
		return status.OkStatus()
	}

	return observed.Unobserve()
}

// reloadFromWatch re-applies triggers after the watched file changed and
// the observed configuration was reloaded by the engine. gen is the
// generation the callback was registered for; if it no longer matches the
// manager's current generation, the callback belongs to an obsolete
// watcher and is discarded.
func (m *ConfigManager) reloadFromWatch(gen uint64) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if gen != m.observeGen {
		// Stale callback from a superseded watcher.
		return
	}

	observed := m.ObservedConfig
	if observed == nil {
		return
	}

	// The engine watcher reloaded the file into the observed config
	// before invoking the callback. If a change invalidated the content
	// (e.g. parse failure), OnChange fails and we keep the last known
	// good OnlineConfig.
	result, st := m.OnChange(observed)
	if !st.Ok() {
		return
	}

	if result == nil {
		return
	}

	m.OnlineConfig = result
}

// SaveConfigFile saves the supplied configuration to a file.
func (m *ConfigManager) SaveConfigFile(path string, c Config) status.Status {
	if path == "" {
		return status.InvalidArgumentErrorf("configuration file path is empty")
	}

	if c == nil {
		return status.InvalidArgumentErrorf("configuration is nil")
	}

	return c.Dump(path)
}

// cloneConfig creates an independent configuration instance.
func cloneConfig(c Config) (Config, status.Status) {
	if c == nil {
		return nil, status.InvalidArgumentErrorf("configuration is nil")
	}

	result := c.Clone()
	if result == nil {
		return nil, status.InternalErrorf("failed to clone configuration")
	}

	return result, status.OkStatus()
}

// LoadConfigFile loads a configuration using the default manager.
func LoadConfigFile(path string) (Config, status.Status) {
	return GConfig.LoadConfigFile(path)
}

// SaveConfigFile saves a configuration using the default manager.
func SaveConfigFile(path string, c Config) status.Status {
	return GConfig.SaveConfigFile(path, c)
}
