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

	// loadMu serializes complete load operations so concurrent loads
	// cannot interleave. Lock order: loadMu -> mu.
	loadMu sync.Mutex
}

// LoadConfigFile loads a configuration file and applies registered triggers.
func (m *ConfigManager) LoadConfigFile(path string) (Config, status.Status) {
	// Serialize complete load operations so concurrent loads cannot
	// interleave.
	m.loadMu.Lock()
	defer m.loadMu.Unlock()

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
		// Processing failed: keep the previously valid configuration.
		return nil, st
	}

	if result == nil {
		return nil, status.InternalErrorf("configuration processing returned nil")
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
