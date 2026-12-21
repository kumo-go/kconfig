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

import "github.com/kumo-go/status"

// Background returns an independent read-only view of the background
// configuration.
func (m *Config) Background() *ConfigView {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return snapshotConfigView(m.bgConfig)
}

// BackgroundWriter returns a write handle over the background
// configuration.
//
// The handle is only available before the online configuration is
// initialized. Once a configuration has been loaded, the background
// configuration becomes immutable and this method returns a
// FailedPrecondition status.
func (m *Config) BackgroundWriter() (*ConfigWriter, status.Status) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.bgConfig == nil {
		return nil, status.FailedPreconditionErrorf(
			"background configuration is not initialized",
		)
	}

	if m.onlineConfig != nil {
		return nil, status.FailedPreconditionErrorf(
			"background configuration is locked after the online configuration is initialized",
		)
	}

	return newConfigCoreWriter(m.bgConfig), status.OkStatus()
}

// Online returns an independent read-only view of the online configuration.
func (m *Config) Online() *ConfigView {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return snapshotConfigView(m.onlineConfig)
}

// Observed returns an independent read-only view of the observed configuration.
func (m *Config) Observed() *ConfigView {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return snapshotConfigView(m.observedConfig)
}

// snapshotConfigView creates an independent read-only snapshot.
func snapshotConfigView(c ConfigCore) *ConfigView {
	if c == nil {
		return nil
	}

	clone := c.Clone()
	if clone == nil {
		return nil
	}

	return newConfigCoreView(clone)
}
