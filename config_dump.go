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
	"os"
	"path/filepath"
	"strings"

	"github.com/kumo-go/kconfig/identity"
	"github.com/kumo-go/status"
)

// SaveConfigFile saves a configuration using the default manager.
func SaveConfigFile(path string, c ConfigCore) status.Status {

	return GConfig.SaveConfigFile(path, c)
}

// SaveConfigFile saves the supplied configuration to the exact file path.
//
// The format is detected from the path extension. If the extension is not
// registered, the configuration's original ConfigType is used.
func (m *Config) SaveConfigFile(
	path string,
	c ConfigCore,
) status.Status {
	if path == "" {
		return status.InvalidArgumentErrorf(
			"configuration file path is empty",
		)
	}

	if c == nil {
		return status.InvalidArgumentErrorf(
			"configuration is nil",
		)
	}

	id, err := identity.NewIdentity(path)
	if err != nil {
		return status.InvalidArgumentWrap(
			"invalid configuration identity",
			err,
		)
	}

	configType := id.Type
	if configType == identity.AutoDetectType {
		configType = c.Type()
	}

	return m.DumpFileExactType(path, c, configType)
}

// Dump exports the configuration using its original ConfigType.
func (m *Config) Dump(c ConfigViewCore) (string, status.Status) {
	if c == nil {
		return "", status.InvalidArgumentErrorf(
			"configuration is nil",
		)
	}

	return c.Dump(c.Type())
}

// DumpType exports the configuration using the specified ConfigType.
func (m *Config) DumpType(
	c ConfigViewCore,
	configType identity.ConfigType,
) (string, status.Status) {
	if c == nil {
		return "", status.InvalidArgumentErrorf(
			"configuration is nil",
		)
	}

	return c.Dump(configType)
}

// DumpFile exports the configuration to a file.
//
// If the path extension does not match the configuration's ConfigType,
// the extension is replaced with a registered extension for that exact
// ConfigType.
func (m *Config) DumpFile(
	path string,
	c ConfigViewCore,
) status.Status {
	if c == nil {
		return status.InvalidArgumentErrorf(
			"configuration is nil",
		)
	}

	return m.DumpFileType(path, c, c.Type())
}

// DumpFileType exports the configuration to a file using the specified
// ConfigType.
//
// The file extension is automatically adjusted to an extension registered
// for the exact ConfigType. Different ConfigTypes are not interchangeable,
// even if they share the same ConfigRealType.
func (m *Config) DumpFileType(
	path string,
	c ConfigViewCore,
	configType identity.ConfigType,
) status.Status {
	if path == "" {
		return status.InvalidArgumentErrorf(
			"configuration file path is empty",
		)
	}

	if c == nil {
		return status.InvalidArgumentErrorf(
			"configuration is nil",
		)
	}

	if configType == identity.AutoDetectType ||
		configType == identity.UnknownType {
		return status.InvalidArgumentErrorf(
			"invalid configuration type",
		)
	}

	ext := filepath.Ext(path)
	currentExt := strings.TrimPrefix(ext, ".")

	// Keep the existing extension only when it maps to the exact
	// requested ConfigType.
	if currentExt != "" {
		currentType, ok := identity.ConfigTypeFromExt(currentExt)
		if ok && currentType == configType {
			return m.DumpFileExactType(path, c, configType)
		}
	}

	// Find a registered extension for the exact ConfigType.
	// SupportedExts is supplied by identity and includes dynamically
	// registered extensions.
	var targetExt string

	for _, candidate := range identity.SupportedExts() {
		candidateType, ok := identity.ConfigTypeFromExt(candidate)
		if ok && candidateType == configType {
			targetExt = candidate
			break
		}
	}

	if targetExt == "" {
		return status.InvalidArgumentErrorf(
			"no extension registered for configuration type %d",
			configType,
		)
	}

	basePath := strings.TrimSuffix(path, ext)
	targetPath := basePath + "." + targetExt

	return m.DumpFileExactType(targetPath, c, configType)
}

// DumpFileExact exports the configuration without changing the supplied path.
func (m *Config) DumpFileExact(
	path string,
	c ConfigViewCore,
) status.Status {
	if c == nil {
		return status.InvalidArgumentErrorf(
			"configuration is nil",
		)
	}

	return m.DumpFileExactType(path, c, c.Type())
}

// DumpFileExactType exports the configuration using the specified ConfigType
// without changing the supplied path.
func (m *Config) DumpFileExactType(
	path string,
	c ConfigViewCore,
	configType identity.ConfigType,
) status.Status {
	if path == "" {
		return status.InvalidArgumentErrorf(
			"configuration file path is empty",
		)
	}

	if c == nil {
		return status.InvalidArgumentErrorf(
			"configuration is nil",
		)
	}

	content, st := c.Dump(configType)
	if !st.Ok() {
		return st
	}

	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return status.InternalErrorf(
			"failed to write configuration file: %v",
			err,
		)
	}

	return status.OkStatus()
}
