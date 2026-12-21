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

	"github.com/kumo-go/kconfig/identity"
	"github.com/kumo-go/kconfig/observe"
	"github.com/kumo-go/status"
)

type ConfigTrigger interface {
	Prefix() string

	OnLoad(biConf *ConfigView, loadConf *ConfigView, out *ConfigWriter) status.Status
	OnUpdate(onlineConf *ConfigView, loadConf *ConfigView, out *ConfigWriter) status.Status
}

type ConfigRegistry interface {
	ConfigTriggers() []ConfigTrigger
}

type ConfigCreator func(name string) ConfigCore

var (
	GConfig = Manager{
		Creator: NewEngineConfig,
	}
	GConfigOption = ConfigOption{
		ImmutablePanic: true,
	}
)

type Manager struct {
	mu sync.RWMutex

	bgConfig       ConfigCore
	onlineConfig   ConfigCore
	observedConfig ConfigCore

	bgName     string
	onlineName string

	ConfigRegistry ConfigRegistry
	Creator        ConfigCreator

	// loadMu serializes complete load operations so concurrent loads
	// cannot interleave. Lock order: loadMu -> mu.
	loadMu sync.Mutex

	// observeMu protects observer lifecycle operations.
	observeMu sync.Mutex
	observer  observe.Observer
	observing bool
}

// NewManager creates a configuration manager with the specified configuration names.
func NewManager(bgName, onlineName string) *Manager {
	m := &Manager{
		bgName:     bgName,
		onlineName: onlineName,
		Creator:    NewEngineConfig,
	}

	m.bgConfig = m.Creator(bgName)

	return m
}

// StartObserve starts observing configuration changes.
//
// The observer must have completed Bootstrap and its initial configuration
// must already have been applied using ApplyStandard.
func (m *Manager) StartObserve() status.Status {
	m.observeMu.Lock()
	defer m.observeMu.Unlock()

	if m.observer == nil {
		return status.FailedPreconditionErrorf(
			"observer is not initialized",
		)
	}

	if m.observing {
		return status.FailedPreconditionErrorf(
			"observer is already running",
		)
	}

	if st := m.observer.Start(m); !st.Ok() {
		return st
	}

	m.observing = true
	return status.OkStatus()
}

// StopObserve stops observing configuration changes.
//
// The observer remains assigned to this manager and can be started again.
func (m *Manager) StopObserve() status.Status {
	m.observeMu.Lock()
	defer m.observeMu.Unlock()

	if m.observer == nil {
		return status.FailedPreconditionErrorf(
			"observer is not initialized",
		)
	}

	if !m.observing {
		return status.OkStatus()
	}

	if st := m.observer.Stop(); !st.Ok() {
		return st
	}

	m.observing = false
	return status.OkStatus()
}

// ReceiveItem processes a configuration update delivered by an Observer.
//
// The Observer commits the new Standard after this method returns OK.
// Therefore, this method must not call ApplyStandard.
func (m *Manager) ReceiveItem(item observe.Item) status.Status {
	m.loadMu.Lock()
	defer m.loadMu.Unlock()

	m.mu.Lock()
	defer m.mu.Unlock()

	if m.Creator == nil {
		return status.FailedPreconditionErrorf(
			"config creator is not initialized",
		)
	}

	loadConf := m.Creator("observed")
	if loadConf == nil {
		return status.InternalErrorf(
			"config creator returned nil",
		)
	}

	configType := identity.AutoDetectType
	if m.observedConfig != nil {
		configType = m.observedConfig.Type()
	}

	if st := loadConf.LoadString(item.NewConfig, configType); !st.Ok() {
		return st
	}

	var (
		result ConfigCore
		st     status.Status
	)

	if m.onlineConfig == nil {
		result, st = m.OnLoad(loadConf)
	} else {
		result, st = m.OnChange(loadConf)
	}

	if !st.Ok() {
		return st
	}

	if result == nil {
		return status.InternalErrorf(
			"configuration processing returned nil",
		)
	}

	m.publish(loadConf, result)

	return status.OkStatus()
}

// publish stores the loaded configuration and freezes the background configuration.
func (m *Manager) publish(loadConf, result ConfigCore) {
	m.observedConfig = loadConf
	m.onlineConfig = result
	if m.bgConfig != nil {
		m.bgConfig.Immutable()
	}
}

// OnLoad processes the initial configuration.
func (m *Manager) OnLoad(loadConf ConfigCore) (ConfigCore, status.Status) {
	triggers := m.ConfigTriggers()

	if len(triggers) == 0 {
		return cloneConfig(loadConf)
	}

	if m.Creator == nil {
		return nil, status.FailedPreconditionErrorf(
			"config creator is not initialized",
		)
	}

	out := m.Creator("online")
	if out == nil {
		return nil, status.InternalErrorf(
			"config creator returned nil output",
		)
	}

	for _, trigger := range triggers {
		if trigger == nil {
			continue
		}

		if st := trigger.OnLoad(m.bgConfig.View(), loadConf.View(), out.Writer()); !st.Ok() {
			return nil, st
		}
	}

	return out, status.OkStatus()
}

// OnChange processes a configuration update.
func (m *Manager) OnChange(loadConf ConfigCore) (ConfigCore, status.Status) {
	triggers := m.ConfigTriggers()

	if len(triggers) == 0 {
		return cloneConfig(loadConf)
	}

	if m.Creator == nil {
		return nil, status.FailedPreconditionErrorf(
			"config creator is not initialized",
		)
	}

	out := m.Creator("online")
	if out == nil {
		return nil, status.InternalErrorf(
			"config creator returned nil output",
		)
	}

	for _, trigger := range triggers {
		if trigger == nil {
			continue
		}

		if st := trigger.OnUpdate(m.onlineConfig.View(), loadConf.View(), out.Writer()); !st.Ok() {
			return nil, st
		}
	}

	return out, status.OkStatus()
}

// ConfigTriggers returns the registered triggers.
func (m *Manager) ConfigTriggers() []ConfigTrigger {
	if m.ConfigRegistry == nil {
		return nil
	}

	triggers := m.ConfigRegistry.ConfigTriggers()
	if len(triggers) == 0 {
		return nil
	}

	return triggers
}

// cloneConfig creates an independent configuration instance.
func cloneConfig(c ConfigCore) (ConfigCore, status.Status) {
	if c == nil {
		return nil, status.InvalidArgumentErrorf(
			"configuration is nil",
		)
	}

	result := c.Clone()
	if result == nil {
		return nil, status.InternalErrorf(
			"failed to clone configuration",
		)
	}

	return result, status.OkStatus()
}
