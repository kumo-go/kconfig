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

	background := m.Creator("background")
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
