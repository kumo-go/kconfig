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
	"crypto/tls"
	"net/http"
	"time"

	"github.com/kumo-go/kconfig/identity"
	"github.com/kumo-go/status"
)

// Item represents a configuration update.
//
// Standard contains the currently committed configuration content.
// NewConfig contains the candidate configuration content to be applied.
type Item struct {
	// Standard is the configuration content expected to be current.
	Standard string

	// NewConfig is the candidate configuration content.
	NewConfig string

	Version int
}

// Receiver handles configuration updates reported by an Observer.
//
// The Observer commits an update only after ReceiveItem returns
// successfully. If processing fails, the previously committed
// configuration remains unchanged.
type Receiver interface {
	// ReceiveItem processes a candidate configuration update.
	ReceiveItem(item Item) status.Status
}

// HTTPOption specifies HTTP configuration source options.
type HTTPOption struct {
	// Client specifies a custom HTTP client.
	// When nil, the observer creates its own client.
	Client *http.Client

	// TLS specifies TLS configuration for HTTPS connections.
	TLS *tls.Config

	// Headers specifies additional HTTP request headers.
	Headers http.Header

	// Timeout specifies the HTTP request timeout.
	Timeout time.Duration
}

// Option specifies the parameters used to initialize and run an Observer.
type Option struct {
	// Identity specifies the configuration source identity.
	Identity identity.Identity

	// Interval specifies the polling interval for periodic fetchers.
	Interval time.Duration

	// EndPoints specifies backend service endpoints.
	EndPoints []identity.Uri

	// HTTP specifies HTTP source options.
	HTTP HTTPOption
}

// Observer defines the lifecycle of a configuration observation source.
//
// The observer lifecycle consists of three stages:
//
//   - Bootstrap: Retrieves the initial configuration content.
//   - Initialization: The caller parses the content and applies it using
//     ApplyStandard. The initial configuration is considered initialized
//     only after ApplyStandard succeeds.
//   - Observation: Start begins monitoring configuration changes and
//     delivers updates to the Receiver. An update is committed only after
//     the Receiver successfully processes it.
//
// Bootstrap and configuration parsing are deliberately separated.
// Observer is responsible for retrieving and tracking configuration content,
// while the caller is responsible for parsing and applying it.
type Observer interface {
	// Bootstrap retrieves the initial configuration content from the
	// configuration source specified by option.
	//
	// It does not parse or commit the returned content. The caller must
	// parse the content and call ApplyStandard to establish the initial
	// configuration before starting observation.
	Bootstrap(option Option) (string, status.Status)

	// Standard returns the currently committed configuration content.
	//
	// Before the initial configuration is applied, the returned value
	// represents the observer's current standard state.
	Standard() string

	// ApplyStandard commits a configuration update.
	//
	// The update is applied only if the currently committed configuration
	// matches item.Standard. If the current configuration has changed,
	// the update is rejected.
	//
	// This method is used both to establish the initial configuration
	// after Bootstrap and to commit subsequent updates.
	ApplyStandard(item Item) status.Status

	// Start begins observing configuration changes and delivers them
	// to receiver.
	//
	// It should be called only after the initial configuration has been
	// successfully parsed and committed using ApplyStandard.
	// Each update is committed only after receiver processes it successfully.
	Start(receiver Receiver) status.Status

	// Stop stops observing configuration changes.
	//
	// After Stop returns successfully, no further configuration updates
	// are delivered to the receiver.
	Stop() status.Status
}
