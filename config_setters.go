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
	"github.com/kumo-go/kconfig/observe"
	"github.com/kumo-go/status"
)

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
