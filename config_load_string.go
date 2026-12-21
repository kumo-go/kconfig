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
	"github.com/kumo-go/status"
)

// LoadStringBackground loads configuration data from a string
// and sets it as the background configuration.
func (m *Config) LoadStringBackground(
	content string,
	configType identity.ConfigType,
) status.Status {
	if m == nil {
		return status.InvalidArgumentErrorf("config manager is nil")
	}

	if m.Creator == nil {
		return status.FailedPreconditionErrorf(
			"config creator is not initialized",
		)
	}

	if m.bgName == "" {
		return status.FailedPreconditionErrorf(
			"background configuration name is empty",
		)
	}

	background := m.Creator(m.bgName)
	if background == nil {
		return status.InternalErrorf(
			"config creator returned nil",
		)
	}

	if st := background.LoadString(content, configType); !st.Ok() {
		return st
	}

	return m.SetBackground(background)
}

// LoadString loads configuration data from a string.
func (m *Config) LoadString(
	content string,
	configType identity.ConfigType,
) (ConfigCore, status.Status) {
	if m == nil {
		return nil, status.InvalidArgumentErrorf("config manager is nil")
	}

	m.loadMu.Lock()
	defer m.loadMu.Unlock()

	if m.Creator == nil {
		return nil, status.FailedPreconditionErrorf(
			"config creator is not initialized",
		)
	}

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

	loadConf := m.Creator(m.bgName)
	if loadConf == nil {
		return nil, status.InternalErrorf(
			"config creator returned nil",
		)
	}

	// Copy environment variable settings from the background configuration.
	loadConf.CloneEnvSettings(m.bgConfig)

	if st := loadConf.LoadString(content, configType); !st.Ok() {
		return nil, st
	}

	m.mu.Lock()
	defer m.mu.Unlock()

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
		return nil, st
	}

	if result == nil {
		return nil, status.InternalErrorf(
			"configuration processing returned nil",
		)
	}

	returnConfig, st := cloneConfig(result)
	if !st.Ok() {
		return nil, st
	}

	m.observedConfig = loadConf
	m.onlineConfig = result

	return returnConfig, status.OkStatus()
}

// LoadStringAutoDetect loads configuration data from a string
// and automatically detects the configuration format.
func (m *Config) LoadStringAutoDetect(
	content string,
) (ConfigCore, status.Status) {
	return m.LoadString(content, identity.AutoDetectType)
}

// LoadStringBackgroundAutoDetect loads background configuration data
// from a string and automatically detects the configuration format.
func (m *Config) LoadStringBackgroundAutoDetect(
	content string,
) (ConfigCore, status.Status) {
	return m.LoadStringBackground(content, identity.AutoDetectType)
}
