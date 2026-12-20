// Copyright © 2014 Steve Francia <spf@spf13.com>.
//
// Use of this source code is governed by an MIT-style
// license that can be found in the LICENSE file.

package engine

import (
	"fmt"

	"github.com/kumo-go/status"
)

// ConfigMarshalError returns an INTERNAL status for a configuration marshal failure.
func ConfigMarshalError(cause error) status.Status {
	return status.InternalWrap(
		fmt.Sprintf("While marshaling config: %s", cause),
		cause,
	)
}

// UnsupportedConfigError returns an UNIMPLEMENTED status for an unsupported configuration type.
func UnsupportedConfigError(configType string) status.Status {
	return status.UnimplementedErrorf("Unsupported Config Type %q", configType)
}

// ConfigFileNotFoundError returns a NOT_FOUND status for a missing configuration file.
func ConfigFileNotFoundError(name, locations string) status.Status {
	return status.NotFoundErrorf(
		"Config File %q Not Found in %q",
		name,
		locations,
	)
}

// ConfigFileAlreadyExistsError returns an ALREADY_EXISTS status.
func ConfigFileAlreadyExistsError(filename string) status.Status {
	return status.AlreadyExistsErrorf(
		"Config File %q Already Exists",
		filename,
	)
}

// ConfigParseError returns an INVALID_ARGUMENT status for a configuration parse failure.
func ConfigParseError(cause error) status.Status {
	return status.InvalidArgumentWrap(
		fmt.Sprintf("While parsing config: %s", cause),
		cause,
	)
}
