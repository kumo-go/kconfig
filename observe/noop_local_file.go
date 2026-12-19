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
	"os"
	"sync"

	"github.com/kumo-go/kconfig/identity"
	"github.com/kumo-go/status"
)

// NoopLocalFileObserver reads a local configuration file without
// monitoring or delivering subsequent updates.
type NoopLocalFileObserver struct {
	mu sync.RWMutex

	path         string
	standard     string
	bootstrapped bool
	initialized  bool
}

// NewNoopLocalFileObserver creates a local file observer without monitoring.
func NewNoopLocalFileObserver() *NoopLocalFileObserver {
	return &NoopLocalFileObserver{}
}

// Bootstrap reads the initial configuration content from a local file.
func (o *NoopLocalFileObserver) Bootstrap(option Option) (string, status.Status) {
	if option.Identity.Url.Type != identity.LocalFileType {
		return "", status.InvalidArgumentErrorf(
			"noop local file observer requires a local file identity",
		)
	}

	uri := option.Identity.Url
	if err := uri.Normalize(); err != nil {
		return "", status.InvalidArgumentWrap(
			"invalid local configuration URI",
			err,
		)
	}

	path, st := localFilePath(uri)
	if !st.Ok() {
		return "", st
	}

	o.mu.Lock()
	defer o.mu.Unlock()

	if o.bootstrapped {
		return "", status.FailedPreconditionErrorf(
			"observer has already been bootstrapped",
		)
	}

	content, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", status.NotFoundWrap(
				"configuration file does not exist",
				err,
			)
		}

		return "", status.InternalWrap(
			"failed to read configuration file",
			err,
		)
	}

	o.path = path
	o.bootstrapped = true

	return string(content), status.OkStatus()
}

// Standard returns the initially committed configuration content.
func (o *NoopLocalFileObserver) Standard() string {
	o.mu.RLock()
	defer o.mu.RUnlock()

	return o.standard
}

// ApplyStandard commits the initial configuration content.
func (o *NoopLocalFileObserver) ApplyStandard(item Item) status.Status {
	o.mu.Lock()
	defer o.mu.Unlock()

	if !o.bootstrapped {
		return status.FailedPreconditionErrorf(
			"observer has not been bootstrapped",
		)
	}

	if o.initialized {
		return status.FailedPreconditionErrorf(
			"initial configuration has already been applied",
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
func (o *NoopLocalFileObserver) Start(receiver Receiver) status.Status {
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
func (o *NoopLocalFileObserver) Stop() status.Status {
	return status.OkStatus()
}

// Compile-time interface check.
var _ Observer = (*NoopLocalFileObserver)(nil)
