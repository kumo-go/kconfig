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

// background returns the initialized background configuration.
func (m *Config) background() ConfigCore {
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

// BindEnvBackground binds a background configuration key to environment
// variables.
func (m *Config) BindEnvBackground(key string, envNames ...string) status.Status {
	return m.background().BindEnv(key, envNames...)
}

// SetEnvPrefixBackground sets the environment variable prefix.
func (m *Config) SetEnvPrefixBackground(prefix string) {
	m.background().SetEnvPrefix(prefix)
}

// AutomaticEnvBackground enables automatic environment variable lookup.
func (m *Config) AutomaticEnvBackground() {
	m.background().AutomaticEnv()
}

// SetEnvKeyReplacerBackground sets the environment key replacer.
func (m *Config) SetEnvKeyReplacerBackground(replacer *strings.Replacer) {
	m.background().SetEnvKeyReplacer(replacer)
}

// AllowEmptyEnvBackground controls whether empty environment variables
// are considered set.
func (m *Config) AllowEmptyEnvBackground(allow bool) {
	m.background().AllowEmptyEnv(allow)
}
