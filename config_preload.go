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
	"strings"

	"github.com/kumo-go/status"
)

// Background returns the initialized background configuration.
func (m *Manager) background() ConfigCore {
	if m == nil {
		panic("config manager is nil")
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.bgConfig == nil {
		panic("background configuration is nil")
	}

	return m.bgConfig
}

// BindEnv binds a background configuration key to environment
// variables.
func (m *Manager) BindEnv(key string, envNames ...string) status.Status {
	writer, st := m.BackgroundWriter()
	if !st.Ok() {
		return st
	}

	return writer.BindEnv(key, envNames...)
}

// SetEnvPrefix sets the environment variable prefix.
func (m *Manager) SetEnvPrefix(prefix string) status.Status {
	writer, st := m.BackgroundWriter()
	if !st.Ok() {
		return st
	}

	return writer.SetEnvPrefix(prefix)
}

// AutomaticEnv enables automatic environment variable lookup.
func (m *Manager) AutomaticEnv() status.Status {
	writer, st := m.BackgroundWriter()
	if !st.Ok() {
		return st
	}

	return writer.AutomaticEnv()
}

// SetEnvKeyReplacer sets the environment key replacer.
func (m *Manager) SetEnvKeyReplacer(replacer *strings.Replacer) status.Status {
	writer, st := m.BackgroundWriter()
	if !st.Ok() {
		return st
	}

	return writer.SetEnvKeyReplacer(replacer)
}

// AllowEmptyEnv controls whether empty environment variables
// are considered set.
func (m *Manager) AllowEmptyEnv(allow bool) status.Status {
	writer, st := m.BackgroundWriter()
	if !st.Ok() {
		return st
	}

	return writer.AllowEmptyEnv(allow)
}

func (m *Manager) BindEnvOrDie(key, envName string) {
	if st := m.BindEnv(key, envName); !st.Ok() {
		panic(st)
	}
}
