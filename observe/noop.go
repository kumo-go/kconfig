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

package observe

import (
	"sync"

	"github.com/kumo-go/status"
)

// NoopObserver stores configuration content and does not watch for changes.
//
// LoadString uses it so a string load has an Observer to commit, the same
// way file and remote loads do. Start and Stop do not run a loop.
type NoopObserver struct {
	mu sync.RWMutex

	content      string
	standard     string
	bootstrapped bool
	initialized  bool
}

// NewNoopObserver creates an observer that stores content.
//
// content is returned by Bootstrap and is not committed until ApplyStandard.
func NewNoopObserver(content string) *NoopObserver {
	return &NoopObserver{
		content: content,
	}
}

// Bootstrap returns the stored configuration content.
//
// It does not commit that content. The caller parses it and then calls
// ApplyStandard.
func (o *NoopObserver) Bootstrap(option Option) (string, status.Status) {
	o.mu.Lock()
	defer o.mu.Unlock()

	if o.bootstrapped {
		return "", status.FailedPreconditionErrorf(
			"observer has already been bootstrapped",
		)
	}

	o.bootstrapped = true
	return o.content, status.OkStatus()
}

// Standard returns the committed configuration content.
func (o *NoopObserver) Standard() string {
	o.mu.RLock()
	defer o.mu.RUnlock()

	return o.standard
}

// ApplyStandard commits a configuration update.
//
// The update is applied only when the committed content matches item.Standard.
// Later updates are committed the same way, so a string load can replace the
// stored content.
func (o *NoopObserver) ApplyStandard(item Item) status.Status {
	o.mu.Lock()
	defer o.mu.Unlock()

	if !o.bootstrapped {
		return status.FailedPreconditionErrorf(
			"observer has not been bootstrapped",
		)
	}

	if o.standard != item.Standard {
		return status.AbortedErrorf(
			"configuration standard has changed",
		)
	}

	o.standard = item.NewConfig
	o.initialized = true

	return status.OkStatus()
}

// Start does nothing because this observer does not monitor configuration changes.
func (o *NoopObserver) Start(receiver Receiver) status.Status {
	o.mu.RLock()
	defer o.mu.RUnlock()

	if !o.bootstrapped {
		return status.FailedPreconditionErrorf(
			"observer has not been bootstrapped",
		)
	}

	if !o.initialized {
		return status.FailedPreconditionErrorf(
			"initial configuration has not been applied",
		)
	}

	return status.OkStatus()
}

// Stop does nothing because this observer has no background tasks.
func (o *NoopObserver) Stop() status.Status {
	return status.OkStatus()
}

// Compile-time interface check.
var _ Observer = (*NoopObserver)(nil)
