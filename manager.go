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
	"os"
	"sync"

	"github.com/kumo-go/kconfig/identity"
	"github.com/kumo-go/kconfig/observe"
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

	// observeMu protects observer lifecycle operations.
	observeMu sync.Mutex
	observer  observe.Observer
	observing bool
}

// SetObserver sets the configuration observer.
//
// The observer must have completed Bootstrap and the caller must have
// parsed and applied its initial configuration using ApplyStandard.
//
// An observer can only be assigned once. Replacing it requires creating
// a new ConfigManager after stopping the current manager.
func (m *ConfigManager) SetObserver(observer observe.Observer) status.Status {
	if observer == nil {
		return status.InvalidArgumentErrorf("observer is nil")
	}

	m.observeMu.Lock()
	defer m.observeMu.Unlock()

	if m.observer != nil {
		return status.FailedPreconditionErrorf(
			"observer has already been set",
		)
	}

	m.observer = observer
	return status.OkStatus()
}

// StartObserve starts observing configuration changes.
//
// The observer must have completed Bootstrap and its initial configuration
// must already have been applied using ApplyStandard.
func (m *ConfigManager) StartObserve() status.Status {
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
func (m *ConfigManager) StopObserve() status.Status {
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
func (m *ConfigManager) ReceiveItem(item observe.Item) status.Status {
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
	if m.ObservedConfig != nil {
		configType = m.ObservedConfig.Type()
	}

	if st := loadConf.LoadString(item.NewConfig, configType); !st.Ok() {
		return st
	}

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
		return st
	}

	if result == nil {
		return status.InternalErrorf(
			"configuration processing returned nil",
		)
	}

	m.ObservedConfig = loadConf
	m.OnlineConfig = result

	return status.OkStatus()
}

// LoadLocalFile loads configuration from a local file.
func (m *ConfigManager) LoadLocalFile(path string) (Config, status.Status) {
	return m.loadConfigFile(
		path,
		observe.NewLocalFileObserver(),
		observe.Option{},
	)
}

// LoadIdentity loads configuration from a local file Identity.
func (m *ConfigManager) LoadIdentity(id identity.Identity) (Config, status.Status) {
	if id.Url.Type != identity.LocalFileType {
		return nil, status.InvalidArgumentErrorf(
			"identity is not a local file",
		)
	}

	path := id.Url.LocalPath()
	if path == "" {
		return nil, status.InvalidArgumentErrorf(
			"configuration file path is empty",
		)
	}

	return m.loadIdentity(
		id,
		path,
		observe.NewLocalFileObserver(),
		observe.Option{},
	)
}

// LoadPeriod loads configuration using a periodic observer.
func (m *ConfigManager) LoadPeriod(path string) (Config, status.Status) {
	return m.loadConfigFile(
		path,
		observe.NewPeriodLocalObserver(),
		observe.Option{},
	)
}

// LoadHTTP loads configuration using an HTTP observer.
func (m *ConfigManager) LoadHTTP(path string) (Config, status.Status) {
	return m.loadConfigFile(
		path,
		observe.NewHTTPObserver(),
		observe.Option{},
	)
}

// LoadRedis loads configuration using a Redis observer.
func (m *ConfigManager) LoadRedis(path string) (Config, status.Status) {
	return m.loadConfigFile(
		path,
		observe.NewRedisObserver(),
		observe.Option{},
	)
}

// LoadEtcd loads configuration using an Etcd observer.
func (m *ConfigManager) LoadEtcd(
	path string,
	endpoints []identity.Uri,
) (Config, status.Status) {
	return m.loadConfigFile(
		path,
		observe.NewEtcdObserver(),
		observe.Option{
			EndPoints: endpoints,
		},
	)
}

// loadConfigFile resolves the configuration identity from a path,
// then delegates the loading process to loadIdentity.
func (m *ConfigManager) loadConfigFile(
	path string,
	observer observe.Observer,
	option observe.Option,
) (Config, status.Status) {
	if path == "" {
		return nil, status.InvalidArgumentErrorf(
			"configuration file path is empty",
		)
	}

	id, err := identity.NewIdentity(path)
	if err != nil {
		return nil, status.InvalidArgumentWrap(
			"invalid configuration identity",
			err,
		)
	}

	return m.loadIdentity(*id, path, observer, option)
}

// loadIdentity performs the complete configuration loading process
// using an already resolved Identity and the supplied Observer.
func (m *ConfigManager) loadIdentity(
	id identity.Identity,
	sourceName string,
	observer observe.Observer,
	option observe.Option,
) (Config, status.Status) {
	m.loadMu.Lock()
	defer m.loadMu.Unlock()

	if sourceName == "" {
		return nil, status.InvalidArgumentErrorf(
			"configuration source name is empty",
		)
	}

	if observer == nil {
		return nil, status.InvalidArgumentErrorf(
			"observer is nil",
		)
	}

	if m.Creator == nil {
		return nil, status.FailedPreconditionErrorf(
			"config creator is not initialized",
		)
	}

	m.observeMu.Lock()
	defer m.observeMu.Unlock()

	if m.observer != nil {
		return nil, status.FailedPreconditionErrorf(
			"observer has already been set",
		)
	}

	// Pass the resolved Identity to the Observer.
	option.Identity = id

	content, st := observer.Bootstrap(option)
	if !st.Ok() {
		return nil, st
	}

	// Parse the initial configuration content using the format
	// identified by the source Identity.
	loadConf := m.Creator(sourceName)
	if loadConf == nil {
		return nil, status.InternalErrorf(
			"config creator returned nil",
		)
	}

	if st := loadConf.LoadString(content, id.Type); !st.Ok() {
		return nil, st
	}

	// Apply the existing trigger processing.
	m.mu.Lock()
	defer m.mu.Unlock()

	var result Config

	if m.OnlineConfig == nil {
		result, st = m.OnLoad(loadConf)
	} else {
		result, st = m.OnChange(loadConf)
	}

	if !st.Ok() {
		return nil, st
	}

	if result == nil {
		return nil, status.InternalErrorf(
			"configuration processing returned nil",
		)
	}

	// Commit the initial configuration to the Observer.
	st = observer.ApplyStandard(observe.Item{
		Standard:  observer.Standard(),
		NewConfig: content,
	})
	if !st.Ok() {
		return nil, st
	}

	// Publish the successfully initialized configuration and Observer.
	m.ObservedConfig = loadConf
	m.OnlineConfig = result
	m.observer = observer

	return result, status.OkStatus()
}

// OnLoad processes the initial configuration.
func (m *ConfigManager) OnLoad(loadConf Config) (Config, status.Status) {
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
		return status.InvalidArgumentErrorf(
			"configuration file path is empty",
		)
	}

	if c == nil {
		return status.InvalidArgumentErrorf(
			"configuration is nil",
		)
	}

	id, err := identity.NewIdentity(path)
	if err != nil {
		return status.InvalidArgumentWrap(
			"invalid configuration identity",
			err,
		)
	}

	configType := id.Type
	if configType == identity.AutoDetectType {
		configType = c.Type()
	}

	content, st := c.Dump(configType)
	if !st.Ok() {
		return st
	}

	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return status.InternalErrorf(
			"failed to write configuration file: %v",
			err,
		)
	}

	return status.OkStatus()
}

// cloneConfig creates an independent configuration instance.
func cloneConfig(c Config) (Config, status.Status) {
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

// LoadLocalFile loads a configuration using the default manager.
func LoadLocalFile(path string) (Config, status.Status) {
	return GConfig.LoadLocalFile(path)
}

// LoadIdentity loads a configuration Identity using the default manager.
func LoadIdentity(id identity.Identity) (Config, status.Status) {
	return GConfig.LoadIdentity(id)
}

// SaveConfigFile saves a configuration using the default manager.
func SaveConfigFile(path string, c Config) status.Status {
	return GConfig.SaveConfigFile(path, c)
}
