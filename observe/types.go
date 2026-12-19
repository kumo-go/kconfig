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

// Package observe provides configuration observation and update interfaces.
package observe

import (
	"time"

	"github.com/kumo-go/status"
)

// Item represents a configuration update, including the current and new
// configuration contents.
type Item struct {
	// Standard is the current configuration content.
	Standard string

	// NewConfig is the new configuration content.
	NewConfig string
}

// Receiver handles configuration updates reported by an Observer.
type Receiver interface {
	// ReceiveItem processes a configuration update.
	// The update is committed by the Observer only after successful processing.
	ReceiveItem(item Item) status.Status
}

// Option specifies the parameters used to initialize and run an Observer.
type Option struct {
	// Uri specifies the configuration source location.
	Uri string

	// Interval specifies the polling interval for periodic fetchers.
	Interval time.Duration
}

// Observer defines the lifecycle and configuration state management
// of a configuration observation source.
type Observer interface {
	// Standard returns the current configuration content.
	Standard() string

	// ApplyStandard applies a configuration update if the current
	// configuration matches item.Standard.
	// It returns an error if the current configuration has changed.
	ApplyStandard(item Item) status.Status

	// Start starts observing configuration changes and delivers updates
	// to the specified Receiver.
	Start(receiver Receiver, option Option) status.Status

	// Stop stops observing configuration changes.
	Stop() status.Status

	// Bootstrap retrieves the initial configuration during the load phase.
	Bootstrap() (string, status.Status)
}
