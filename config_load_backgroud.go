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

// LoadStringBackground loads configuration data from a string
// into the existing background configuration.
//
// Environment bindings already set on that configuration are kept.
// A new background core is created only when one does not exist yet.
func (m *Manager) LoadStringBackground(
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

	m.loadMu.Lock()
	defer m.loadMu.Unlock()

	m.mu.Lock()
	defer m.mu.Unlock()

	if m.onlineConfig != nil {
		return status.FailedPreconditionErrorf(
			"background configuration is locked after the online configuration is initialized",
		)
	}

	background := m.bgConfig
	if background == nil {
		background = m.Creator(m.bgName)
		if background == nil {
			return status.InternalErrorf(
				"config creator returned nil",
			)
		}
		m.bgConfig = background
	}

	return background.LoadString(content, configType)
}

// LoadStringBackgroundAutoDetect loads background configuration data
// from a string and automatically detects the configuration format.
func (m *Manager) LoadStringBackgroundAutoDetect(
	content string,
) status.Status {
	return m.LoadStringBackground(content, identity.AutoDetectType)
}

// LoadLocalFileBackground loads configuration from a local file into
// the background configuration without starting observation.
func (m *Manager) LoadLocalFileBackground(path string) status.Status {
	if m == nil {
		return status.InvalidArgumentErrorf("config manager is nil")
	}

	id, err := identity.NewIdentity(path)
	if err != nil {
		return status.InvalidArgumentWrap(
			"invalid configuration identity",
			err,
		)
	}

	if id.Url.Type != identity.LocalFileType {
		return status.InvalidArgumentErrorf(
			"identity is not a local file",
		)
	}

	observer := observe.NewNoopLocalFileObserver()
	content, st := observer.Bootstrap(observe.Option{
		Identity: *id,
	})
	if !st.Ok() {
		return st
	}

	return m.LoadStringBackground(content, id.Type)
}

// LoadLocalFileBackground loads a local file into the default manager's
// background configuration.
func LoadLocalFileBackground(path string) status.Status {
	return GConfig.LoadLocalFileBackground(path)
}
