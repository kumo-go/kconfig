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
	"github.com/kumo-go/status"
)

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

///////////////////////////////////////////////////////////////////
// getters

// GetRaw returns a raw value from the online configuration.
func (m *Config) GetRaw(key string) (any, status.Status) {
	return m.Online().GetRaw(key)
}

// GetBool returns a bool value from the online configuration.
func (m *Config) GetBool(key string) (bool, status.Status) {
	return m.Online().GetBool(key)
}

// GetInt returns an int value from the online configuration.
func (m *Config) GetInt(key string) (int, status.Status) {
	return m.Online().GetInt(key)
}

// GetFloat returns a float64 value from the online configuration.
func (m *Config) GetFloat(key string) (float64, status.Status) {
	return m.Online().GetFloat(key)
}

// GetString returns a string value from the online configuration.
func (m *Config) GetString(key string) (string, status.Status) {
	return m.Online().GetString(key)
}

// Exists reports whether a key exists in the online configuration.
func (m *Config) Exists(key string) bool {
	return m.Online().Exists(key)
}

// ContainPrefix reports whether the online configuration contains
// keys with the specified prefix.
func (m *Config) ContainPrefix(prefix string) bool {
	return m.Online().ContainPrefix(prefix)
}

///////////////////////////////////////////////////////////////////
// background getters

// BackgroundGetRaw returns a raw value from the background configuration.
func (m *Config) BackgroundGetRaw(key string) (any, status.Status) {
	return m.Background().GetRaw(key)
}

// BackgroundGetBool returns a bool value from the background configuration.
func (m *Config) BackgroundGetBool(key string) (bool, status.Status) {
	return m.Background().GetBool(key)
}

// BackgroundGetInt returns an int value from the background configuration.
func (m *Config) BackgroundGetInt(key string) (int, status.Status) {
	return m.Background().GetInt(key)
}

// BackgroundGetFloat returns a float64 value from the background configuration.
func (m *Config) BackgroundGetFloat(key string) (float64, status.Status) {
	return m.Background().GetFloat(key)
}

// BackgroundGetString returns a string value from the background configuration.
func (m *Config) BackgroundGetString(key string) (string, status.Status) {
	return m.Background().GetString(key)
}

// BackgroundExists reports whether a key exists in the background configuration.
func (m *Config) BackgroundExists(key string) bool {
	return m.Background().Exists(key)
}

// BackgroundContainPrefix reports whether the background configuration
// contains keys with the specified prefix.
func (m *Config) BackgroundContainPrefix(prefix string) bool {
	return m.Background().ContainPrefix(prefix)
}

///////////////////////////////////////////////////////////////////
// getters or die

// GetRawOrDie returns a raw value from the online configuration.
// It panics if the operation fails.
func (m *Config) GetRawOrDie(key string) any {
	value, st := m.GetRaw(key)
	if !st.Ok() {
		panic(st)
	}
	return value
}

// GetBoolOrDie returns a bool value from the online configuration.
// It panics if the operation fails.
func (m *Config) GetBoolOrDie(key string) bool {
	value, st := m.GetBool(key)
	if !st.Ok() {
		panic(st)
	}
	return value
}

// GetIntOrDie returns an int value from the online configuration.
// It panics if the operation fails.
func (m *Config) GetIntOrDie(key string) int {
	value, st := m.GetInt(key)
	if !st.Ok() {
		panic(st)
	}
	return value
}

// GetFloatOrDie returns a float64 value from the online configuration.
// It panics if the operation fails.
func (m *Config) GetFloatOrDie(key string) float64 {
	value, st := m.GetFloat(key)
	if !st.Ok() {
		panic(st)
	}
	return value
}

// GetStringOrDie returns a string value from the online configuration.
// It panics if the operation fails.
func (m *Config) GetStringOrDie(key string) string {
	value, st := m.GetString(key)
	if !st.Ok() {
		panic(st)
	}
	return value
}

///////////////////////////////////////////////////////////////////
// background getters or die

// BackgroundGetRawOrDie returns a raw value from the background configuration.
// It panics if the operation fails.
func (m *Config) BackgroundGetRawOrDie(key string) any {
	value, st := m.BackgroundGetRaw(key)
	if !st.Ok() {
		panic(st)
	}
	return value
}

// BackgroundGetBoolOrDie returns a bool value from the background configuration.
// It panics if the operation fails.
func (m *Config) BackgroundGetBoolOrDie(key string) bool {
	value, st := m.BackgroundGetBool(key)
	if !st.Ok() {
		panic(st)
	}
	return value
}

// BackgroundGetIntOrDie returns an int value from the background configuration.
// It panics if the operation fails.
func (m *Config) BackgroundGetIntOrDie(key string) int {
	value, st := m.BackgroundGetInt(key)
	if !st.Ok() {
		panic(st)
	}
	return value
}

// BackgroundGetFloatOrDie returns a float64 value from the background configuration.
// It panics if the operation fails.
func (m *Config) BackgroundGetFloatOrDie(key string) float64 {
	value, st := m.BackgroundGetFloat(key)
	if !st.Ok() {
		panic(st)
	}
	return value
}

// BackgroundGetStringOrDie returns a string value from the background configuration.
// It panics if the operation fails.
func (m *Config) BackgroundGetStringOrDie(key string) string {
	value, st := m.BackgroundGetString(key)
	if !st.Ok() {
		panic(st)
	}
	return value
}

///////////////////////////////////////////////////////////////////
// resolve

// Resolve resolves environment variables in the online configuration.
func (m *Config) Resolve(key string) (any, status.Status) {
	online := m.Online()
	if online == nil {
		return nil, status.FailedPreconditionErrorf("online configuration is not initialized")
	}

	return online.Resolve(key)
}

// ResolveOrDie resolves environment variables in the online configuration.
// It panics if the operation fails.
func (m *Config) ResolveOrDie(key string) any {
	value, st := m.Resolve(key)
	if !st.Ok() {
		panic(st)
	}
	return value
}

// BackgroundResolve resolves environment variables in the background configuration.
func (m *Config) BackgroundResolve(key string) (any, status.Status) {
	background := m.Background()
	if background == nil {
		return nil, status.FailedPreconditionErrorf("background configuration is not initialized")
	}

	helper := &ConfigHelper{
		ConfigCore: background.Clone(),
	}
	return helper.Resolve(key)
}

// BackgroundResolveOrDie resolves environment variables in the background configuration.
// It panics if the operation fails.
func (m *Config) BackgroundResolveOrDie(key string) any {
	value, st := m.BackgroundResolve(key)
	if !st.Ok() {
		panic(st)
	}
	return value
}

// AllSettings returns all settings from the online configuration,
// resolving environment variable overrides.
func (m *Config) AllSettings() (map[string]any, status.Status) {
	online := m.Online()
	if online == nil {
		return nil, status.FailedPreconditionErrorf(
			"online configuration is not initialized",
		)
	}

	return online.AllSettings()
}

// BackgroundAllSettings returns all settings from the background
// configuration without resolving environment variable overrides.
func (m *Config) BackgroundAllSettings() (map[string]any, status.Status) {
	background := m.Background()
	if background == nil {
		return nil, status.FailedPreconditionErrorf(
			"background configuration is not initialized",
		)
	}

	return background.AllSettingsWithoutEnv()
}

///////////////////////////////////////////////////////

// ResolveAll resolves all settings in the online configuration,
// including environment variable overrides.
func (m *Config) ResolveAll() (any, status.Status) {
	online := m.Online()
	if online == nil {
		return nil, status.FailedPreconditionErrorf(
			"online configuration is not initialized",
		)
	}

	return online.ResolveAll()
}

// BackgroundResolveAll resolves all settings in the background configuration
// without environment variable overrides.
func (m *Config) BackgroundResolveAll() (any, status.Status) {
	background := m.Background()
	if background == nil {
		return nil, status.FailedPreconditionErrorf(
			"background configuration is not initialized",
		)
	}

	return background.ResolveAllWithoutEnv()
}

// ResolveAllOrDie resolves all settings in the online configuration.
// It panics if the operation fails.
func (m *Config) ResolveAllOrDie() any {
	value, st := m.ResolveAll()
	if !st.Ok() {
		panic(st)
	}
	return value
}

// BackgroundResolveAllOrDie resolves all settings in the background configuration.
// It panics if the operation fails.
func (m *Config) BackgroundResolveAllOrDie() any {
	value, st := m.BackgroundResolveAll()
	if !st.Ok() {
		panic(st)
	}
	return value
}
