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
