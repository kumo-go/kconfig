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
	"path/filepath"
	"strings"
	"sync"

	"github.com/kumo-go/kconfig/identity"
	"github.com/kumo-go/kconfig/observe"
	"github.com/kumo-go/status"
)

type ConfigTrigger interface {
	Prefix() string

	OnLoad(biConf ConfigCore, loadConf ConfigCore, out ConfigCore) status.Status
	OnUpdate(onlineConf ConfigCore, loadConf ConfigCore, out ConfigCore) status.Status
}

type ConfigRegistry interface {
	ConfigTriggers() []ConfigTrigger
}

type ConfigCreator func(name string) ConfigCore

var (
	GConfig = Config{
		Creator: NewEngineConfig,
	}
)

type Config struct {
	mu sync.RWMutex

	bgConfig       ConfigCore
	onlineConfig   ConfigCore
	observedConfig ConfigCore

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

// Background returns an independent read-only view of the background
// configuration.
func (m *Config) Background() ConfigViewCore {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return snapshotConfigView(m.bgConfig)
}

// Online returns an independent read-only view of the online configuration.
func (m *Config) Online() ConfigViewCore {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return snapshotConfigView(m.onlineConfig)
}

// Observed returns an independent read-only view of the observed configuration.
func (m *Config) Observed() ConfigViewCore {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return snapshotConfigView(m.observedConfig)
}

// SetBackground replaces the background configuration with an independent
// clone of the supplied configuration.
func (m *Config) SetBackground(c ConfigCore) status.Status {
	if c == nil {
		return status.InvalidArgumentErrorf(
			"background configuration is nil",
		)
	}

	clone, st := cloneConfig(c)
	if !st.Ok() {
		return st
	}

	m.loadMu.Lock()
	defer m.loadMu.Unlock()

	m.mu.Lock()
	defer m.mu.Unlock()

	m.bgConfig = clone

	return status.OkStatus()
}

// SetObserver sets the configuration observer.
//
// The observer must have completed Bootstrap and the caller must have
// parsed and applied its initial configuration using ApplyStandard.
//
// An observer can only be assigned once. Replacing it requires creating
// a new Config after stopping the current manager.
func (m *Config) SetObserver(observer observe.Observer) status.Status {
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
func (m *Config) StartObserve() status.Status {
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
func (m *Config) StopObserve() status.Status {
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
func (m *Config) ReceiveItem(item observe.Item) status.Status {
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

	m.observedConfig = loadConf
	m.onlineConfig = result

	return status.OkStatus()
}

// LoadLocalFile loads configuration from a local file.
func (m *Config) LoadLocalFile(path string) (ConfigCore, status.Status) {
	return m.loadConfigFile(
		path,
		observe.NewLocalFileObserver(),
		observe.Option{},
	)
}

// LoadIdentity loads configuration from a local file Identity.
func (m *Config) LoadIdentity(id identity.Identity) (ConfigCore, status.Status) {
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
func (m *Config) LoadPeriod(path string) (ConfigCore, status.Status) {
	return m.loadConfigFile(
		path,
		observe.NewPeriodLocalObserver(),
		observe.Option{},
	)
}

// LoadHTTP loads configuration using an HTTP observer.
func (m *Config) LoadHTTP(path string) (ConfigCore, status.Status) {
	return m.loadConfigFile(
		path,
		observe.NewHTTPObserver(),
		observe.Option{},
	)
}

// LoadRedis loads configuration using a Redis observer.
func (m *Config) LoadRedis(path string) (ConfigCore, status.Status) {
	return m.loadConfigFile(
		path,
		observe.NewRedisObserver(),
		observe.Option{},
	)
}

// LoadEtcd loads configuration using an Etcd observer.
func (m *Config) LoadEtcd(
	path string,
	endpoints []identity.Uri,
) (ConfigCore, status.Status) {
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
func (m *Config) loadConfigFile(
	path string,
	observer observe.Observer,
	option observe.Option,
) (ConfigCore, status.Status) {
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
func (m *Config) loadIdentity(
	id identity.Identity,
	sourceName string,
	observer observe.Observer,
	option observe.Option,
) (ConfigCore, status.Status) {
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

	var result ConfigCore

	if m.onlineConfig == nil {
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

	// Create an independent configuration for the caller.
	returnConfig, st := cloneConfig(result)
	if !st.Ok() {
		return nil, st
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
	m.observedConfig = loadConf
	m.onlineConfig = result
	m.observer = observer

	return returnConfig, status.OkStatus()
}

// OnLoad processes the initial configuration.
func (m *Config) OnLoad(loadConf ConfigCore) (ConfigCore, status.Status) {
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

		if st := trigger.OnLoad(m.bgConfig, loadConf, out); !st.Ok() {
			return nil, st
		}
	}

	return out, status.OkStatus()
}

// OnChange processes a configuration update.
func (m *Config) OnChange(loadConf ConfigCore) (ConfigCore, status.Status) {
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

		if st := trigger.OnUpdate(m.onlineConfig, loadConf, out); !st.Ok() {
			return nil, st
		}
	}

	return out, status.OkStatus()
}

// ConfigTriggers returns the registered triggers.
func (m *Config) ConfigTriggers() []ConfigTrigger {
	if m.ConfigRegistry == nil {
		return nil
	}

	triggers := m.ConfigRegistry.ConfigTriggers()
	if len(triggers) == 0 {
		return nil
	}

	return triggers
}

// Dump exports the configuration using its original ConfigType.
func (m *Config) Dump(c ConfigViewCore) (string, status.Status) {
	if c == nil {
		return "", status.InvalidArgumentErrorf(
			"configuration is nil",
		)
	}

	return c.Dump(c.Type())
}

// DumpType exports the configuration using the specified ConfigType.
func (m *Config) DumpType(
	c ConfigViewCore,
	configType identity.ConfigType,
) (string, status.Status) {
	if c == nil {
		return "", status.InvalidArgumentErrorf(
			"configuration is nil",
		)
	}

	return c.Dump(configType)
}

// DumpFile exports the configuration to a file.
//
// If the path extension does not match the configuration's ConfigType,
// the extension is replaced with a registered extension for that exact
// ConfigType.
func (m *Config) DumpFile(
	path string,
	c ConfigViewCore,
) status.Status {
	if c == nil {
		return status.InvalidArgumentErrorf(
			"configuration is nil",
		)
	}

	return m.DumpFileType(path, c, c.Type())
}

// DumpFileType exports the configuration to a file using the specified
// ConfigType.
//
// The file extension is automatically adjusted to an extension registered
// for the exact ConfigType. Different ConfigTypes are not interchangeable,
// even if they share the same ConfigRealType.
func (m *Config) DumpFileType(
	path string,
	c ConfigViewCore,
	configType identity.ConfigType,
) status.Status {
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

	if configType == identity.AutoDetectType ||
		configType == identity.UnknownType {
		return status.InvalidArgumentErrorf(
			"invalid configuration type",
		)
	}

	ext := filepath.Ext(path)
	currentExt := strings.TrimPrefix(ext, ".")

	// Keep the existing extension only when it maps to the exact
	// requested ConfigType.
	if currentExt != "" {
		currentType, ok := identity.ConfigTypeFromExt(currentExt)
		if ok && currentType == configType {
			return m.DumpFileExactType(path, c, configType)
		}
	}

	// Find a registered extension for the exact ConfigType.
	// SupportedExts is supplied by identity and includes dynamically
	// registered extensions.
	var targetExt string

	for _, candidate := range identity.SupportedExts() {
		candidateType, ok := identity.ConfigTypeFromExt(candidate)
		if ok && candidateType == configType {
			targetExt = candidate
			break
		}
	}

	if targetExt == "" {
		return status.InvalidArgumentErrorf(
			"no extension registered for configuration type %d",
			configType,
		)
	}

	basePath := strings.TrimSuffix(path, ext)
	targetPath := basePath + "." + targetExt

	return m.DumpFileExactType(targetPath, c, configType)
}

// DumpFileExact exports the configuration without changing the supplied path.
func (m *Config) DumpFileExact(
	path string,
	c ConfigViewCore,
) status.Status {
	if c == nil {
		return status.InvalidArgumentErrorf(
			"configuration is nil",
		)
	}

	return m.DumpFileExactType(path, c, c.Type())
}

// DumpFileExactType exports the configuration using the specified ConfigType
// without changing the supplied path.
func (m *Config) DumpFileExactType(
	path string,
	c ConfigViewCore,
	configType identity.ConfigType,
) status.Status {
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

// SaveConfigFile saves the supplied configuration to the exact file path.
//
// The format is detected from the path extension. If the extension is not
// registered, the configuration's original ConfigType is used.
func (m *Config) SaveConfigFile(
	path string,
	c ConfigCore,
) status.Status {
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

	return m.DumpFileExactType(path, c, configType)
}

// snapshotConfigView creates an independent read-only snapshot.
func snapshotConfigView(c ConfigCore) ConfigViewCore {
	if c == nil {
		return nil
	}

	clone := c.Clone()
	if clone == nil {
		return nil
	}

	return clone.View()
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

// LoadLocalFile loads a configuration using the default manager.
func LoadLocalFile(path string) (ConfigCore, status.Status) {
	return GConfig.LoadLocalFile(path)
}

// LoadIdentity loads a configuration Identity using the default manager.
func LoadIdentity(id identity.Identity) (ConfigCore, status.Status) {
	return GConfig.LoadIdentity(id)
}

// SaveConfigFile saves a configuration using the default manager.
func SaveConfigFile(path string, c ConfigCore) status.Status {
	return GConfig.SaveConfigFile(path, c)
}
