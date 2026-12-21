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
	"github.com/kumo-go/kconfig/identity"
	"github.com/kumo-go/kconfig/observe"
	"github.com/kumo-go/status"
)

// LoadLocalFile loads a configuration using the default manager.
func LoadLocalFile(path string) (ConfigCore, status.Status) {
	return GConfig.LoadLocalFile(path)
}

// LoadIdentity loads a configuration Identity using the default manager.
func LoadIdentity(id identity.Identity) (ConfigCore, status.Status) {
	return GConfig.LoadIdentity(id)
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

	return m.loadIdentity(*id, observer, option)
}

// loadIdentity performs the complete configuration loading process
// using an already resolved Identity and the supplied Observer.
func (m *Config) loadIdentity(
	id identity.Identity,
	observer observe.Observer,
	option observe.Option,
) (ConfigCore, status.Status) {
	m.loadMu.Lock()
	defer m.loadMu.Unlock()

	if m.bgName == "" {
		return nil, status.FailedPreconditionErrorf(
			"background configuration name is empty",
		)
	}

	if m.onlineName == "" {
		return nil, status.FailedPreconditionErrorf(
			"online configuration name is empty",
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

	// Create the observed configuration using the background name.
	loadConf := m.Creator(m.bgName)
	if loadConf == nil {
		return nil, status.InternalErrorf(
			"config creator returned nil",
		)
	}

	// Copy environment variable settings from the background configuration.
	loadConf.CloneEnvSettings(m.bgConfig)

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
