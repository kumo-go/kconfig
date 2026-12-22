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

// ConfigTrigger defines a configuration change trigger.
//
// A ConfigTrigger observes configuration changes under a specific key prefix.
// It participates in a two-phase configuration update process:
//
//  1. Validation phase: ChangeValidate checks whether the new configuration
//     can be applied. It must not modify the active configuration or apply
//     changes to the component's runtime state.
//
//  2. Apply phase: Apply is called only after all matching triggers have
//     passed validation. It applies the new configuration to the component.
//
// All matching triggers must pass ChangeValidate before any trigger's Apply
// method is called. If validation fails, the update is aborted and no Apply
// method is called.
//
// The same process is used for initial configuration loading and subsequent
// configuration changes.
//
// Configuration update flow:
//
//	Configuration Load / Change
//	            |
//	            v
//	    Collect Matching Triggers
//	            |
//	            v
//	     ChangeValidate (Pass 1)
//	            |
//	            v
//	    All Triggers Validated?
//	         /       \
//	       No         Yes
//	       |           |
//	       v           v
//	     Abort       Apply (Pass 2)
//	       |           |
//	       v           v
//	  No Apply Calls  Apply All Triggers
//	                       |
//	                       v
//	              Configuration Updated
//
// Both phases receive the online configuration and the configuration being
// loaded. The configuration views are read-only from the trigger's perspective.
type ConfigTrigger interface {
	// Prefix returns the configuration key prefix watched by this trigger.
	//
	// The trigger participates in an update when the changed configuration
	// contains keys matching this prefix.
	Prefix() string

	// ChangeValidate validates whether the new configuration can be applied.
	//
	// This method is called during the validation phase, before any trigger
	// is allowed to apply the new configuration.
	//
	// Implementations must perform validation only. They must not modify
	// either configuration view or change the component's active runtime state.
	//
	// Returning an error aborts the entire configuration update. In that case,
	// Apply is not called on any matching trigger.
	ChangeValidate(
		onlineConf *ConfigView,
		loadConf *ConfigView,
	) status.Status

	// Apply applies the new configuration to the component.
	//
	// This method is called during the apply phase, only after every matching
	// trigger has successfully completed ChangeValidate.
	//
	// Apply must not fail. Implementations should perform the actual runtime
	// configuration update using the already validated configuration.
	Apply(
		onlineConf *ConfigView,
		loadConf *ConfigView,
	)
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
	// Lock order: loadMu -> observeMu -> mu.
	observeMu sync.Mutex
	observer  observe.Observer
	observing bool

	// phase is idle, receiving, or loading. It is guarded by loadMu.
	phase loadPhase

	// applied is the resolved configuration from the last successful publish.
	// Guarded by mu. A later load uses it to detect environment changes
	// when the configuration text is unchanged.
	applied map[string]any
}

type loadPhase int

const (
	loadPhaseIdle loadPhase = iota
	loadPhaseReceiving
	loadPhaseLoading
)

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
	defer func() {
		m.phase = loadPhaseIdle
		m.loadMu.Unlock()
	}()

	if m.phase != loadPhaseIdle {
		return status.AbortedErrorf(
			"configuration update was superseded",
		)
	}

	m.phase = loadPhaseReceiving

	m.observeMu.Lock()
	defer m.observeMu.Unlock()

	if m.observer == nil || m.observer.Standard() != item.Standard {
		return status.AbortedErrorf(
			"configuration standard has changed",
		)
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	loadConf, result, st := m.processLoaded(
		"observed",
		item.NewConfig,
		identity.AutoDetectType,
		true,
	)
	if !st.Ok() {
		return st
	}

	if m.observer.Standard() != item.Standard {
		return status.AbortedErrorf(
			"configuration standard has changed",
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

	if settings, st := loadConf.AllSettings(); st.Ok() {
		m.applied = cloneSettings(settings)
	}
}

// processLoaded parses content and runs triggers.
//
// mu must be held. useObservedType selects the type already published
// when configType is auto-detect.
func (m *Manager) processLoaded(
	name string,
	content string,
	configType identity.ConfigType,
	useObservedType bool,
) (ConfigCore, ConfigCore, status.Status) {
	loadConf, st := m.parseLoaded(name, content, configType, useObservedType)
	if !st.Ok() {
		return nil, nil, st
	}

	if m.onlineConfig == nil {
		_, st = m.OnLoad(loadConf)
	} else {
		_, st = m.OnChange(loadConf)
	}

	if !st.Ok() {
		return nil, nil, st
	}

	return loadConf, loadConf, status.OkStatus()
}

// parseLoaded parses content into a new configuration and copies the
// background environment settings. It does not run triggers.
//
// mu must be held.
func (m *Manager) parseLoaded(
	name string,
	content string,
	configType identity.ConfigType,
	useObservedType bool,
) (ConfigCore, status.Status) {
	if m.Creator == nil {
		return nil, status.FailedPreconditionErrorf(
			"config creator is not initialized",
		)
	}

	loadConf := m.Creator(name)
	if loadConf == nil {
		return nil, status.InternalErrorf(
			"config creator returned nil",
		)
	}

	if m.bgConfig != nil {
		loadConf.CloneEnvSettings(m.bgConfig)
	}

	if useObservedType && configType == identity.AutoDetectType && m.observedConfig != nil {
		configType = m.observedConfig.Type()
	}

	if st := loadConf.LoadString(content, configType); !st.Ok() {
		return nil, st
	}

	return loadConf, status.OkStatus()
}

// OnLoad processes the initial configuration.
//
// Initial loading uses the same Validate → Apply flow as OnChange.
// The online configuration passed to triggers is unset.
func (m *Manager) OnLoad(loadConf ConfigCore) (ConfigCore, status.Status) {
	return m.applyConfigTriggers(nil, loadConf)
}

// OnChange processes a configuration update.
//
// Configuration changes use the same Validate → Apply flow as OnLoad.
// Triggers receive the current online configuration and the newly loaded
// configuration.
func (m *Manager) OnChange(loadConf ConfigCore) (ConfigCore, status.Status) {
	return m.applyConfigTriggers(m.onlineConfig, loadConf)
}

// applyConfigTriggers runs registered triggers through Validate then Apply.
//
// The online configuration is not updated here. Callers publish loadConf
// only after this method returns successfully.
func (m *Manager) applyConfigTriggers(
	onlineConf ConfigCore,
	loadConf ConfigCore,
) (ConfigCore, status.Status) {
	if loadConf == nil {
		return nil, status.InvalidArgumentErrorf(
			"configuration is nil",
		)
	}

	onlineView := viewOf(onlineConf)
	loadView := loadConf.View()
	triggers := m.registeredConfigTriggers()

	for _, trigger := range triggers {
		if st := trigger.ChangeValidate(onlineView, loadView); !st.Ok() {
			return nil, st
		}
	}

	for _, trigger := range triggers {
		trigger.Apply(onlineView, loadView)
	}

	return loadConf, status.OkStatus()
}

// registeredConfigTriggers returns registered triggers in registration
// order, skipping nil entries.
func (m *Manager) registeredConfigTriggers() []ConfigTrigger {
	var registered []ConfigTrigger
	for _, trigger := range m.ConfigTriggers() {
		if trigger == nil {
			continue
		}
		registered = append(registered, trigger)
	}
	return registered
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
