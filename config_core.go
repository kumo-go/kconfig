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
	"fmt"
	"strconv"
	"strings"

	"github.com/kumo-go/kconfig/identity"
	"github.com/kumo-go/status"
)

type ConfigOption struct {
	ImmutablePanic bool
}

// ConfigCore provides read and write access to a configuration.
type ConfigCore interface {
	// Name returns the name of the configuration.
	Name() string

	// GetRaw returns the value associated with key without converting its type.
	// It returns a non-OK status if the key does not exist or cannot be read.
	GetRaw(key string) (any, status.Status)

	// GetBool returns the value associated with key as a bool.
	// It returns a non-OK status if the key does not exist or cannot be converted.
	GetBool(key string) (bool, status.Status)

	// GetInt returns the value associated with key as an int.
	// It returns a non-OK status if the key does not exist or cannot be converted.
	GetInt(key string) (int, status.Status)

	// GetFloat returns the value associated with key as a float64.
	// It returns a non-OK status if the key does not exist or cannot be converted.
	GetFloat(key string) (float64, status.Status)

	// GetString returns the value associated with key as a string.
	// It returns a non-OK status if the key does not exist or cannot be converted.
	GetString(key string) (string, status.Status)

	// Exists reports whether key exists in the configuration.
	Exists(key string) bool

	// Dump serializes the configuration using the specified configuration type.
	// It returns the serialized content and operation status.
	Dump(configType identity.ConfigType) (string, status.Status)

	Type() identity.ConfigType

	// ToString returns a string representation of the configuration.
	ToString() string

	// ContainPrefix reports whether the configuration contains any key
	// beginning with prefix.
	ContainPrefix(prefix string) bool

	// Sub returns the configuration view rooted at key.
	Sub(key string) ConfigCore

	// Clone creates an independent copy of this configuration.
	//
	// The returned configuration has the same configuration values as the
	// original, but subsequent changes to either configuration do not affect
	// the other.
	Clone() ConfigCore

	// AllSettings returns all configuration settings, resolving environment variable overrides.
	AllSettings() (map[string]any, status.Status)

	// AllSettingsWithoutEnv returns all configuration settings without resolving environment variable overrides.
	AllSettingsWithoutEnv() (map[string]any, status.Status)

	// View returns a read-only view over the same underlying configuration.
	View() *ConfigView

	// Writer returns a write handle over the same underlying configuration.
	Writer() *ConfigWriter

	// LoadString loads configuration data from the supplied string
	// using the specified configuration type.
	LoadString(content string, configType identity.ConfigType) status.Status

	// SetRaw assigns value to key without type conversion.
	SetRaw(key string, a any) status.Status

	// SetBool assigns a bool value to key.
	SetBool(key string, bool2 bool) status.Status

	// SetInt assigns an int value to key.
	SetInt(key string, v int) status.Status

	// SetFloat assigns a float64 value to key.
	SetFloat(key string, v float64) status.Status

	// SetString assigns a string value to key.
	SetString(key string, v string) status.Status

	// BindEnv binds a configuration key to one or more environment variables.
	// The first matching environment variable is used.
	BindEnv(key string, envNames ...string) status.Status

	// SetEnvPrefix sets the prefix used when looking up environment variables.
	SetEnvPrefix(prefix string) status.Status

	// AutomaticEnv enables automatic environment variable lookup for configuration keys.
	AutomaticEnv() status.Status

	// SetEnvKeyReplacer sets the replacer used to transform configuration keys
	// into environment variable names.
	SetEnvKeyReplacer(replacer *strings.Replacer) status.Status

	// AllowEmptyEnv controls whether empty environment variables are considered set.
	AllowEmptyEnv(allow bool) status.Status

	// CloneEnvSettings copies environment variable settings from src.
	CloneEnvSettings(src ConfigCore) status.Status

	// Immutable marks the configuration so later writes fail.
	Immutable()

	// CheckMutable reports whether the configuration still accepts writes.
	// When the configuration is immutable and opt.ImmutablePanic is set, it panics.
	CheckMutable(opt ConfigOption) status.Status
}

// resolveValue recursively resolves configuration values, converting
// environment variable values to the types of their original
// configuration values using the GetRaw semantics of c.
func resolveValue(c *ConfigView, key string, original any) (any, status.Status) {
	switch node := original.(type) {
	case map[string]any:
		resolved := make(map[string]any, len(node))

		prefix := ""
		if len(key) > 0 {
			prefix = key + "."
		}
		for childKey, childValue := range node {
			childPath := prefix + childKey

			value, st := resolveValue(c, childPath, childValue)
			if !st.Ok() {
				return nil, st
			}

			resolved[childKey] = value
		}

		return resolved, status.OkStatus()

	case map[interface{}]interface{}:
		resolved := make(map[string]any, len(node))

		for childKey, childValue := range node {
			stringKey, ok := childKey.(string)
			if !ok {
				return nil, status.InvalidArgumentErrorf(
					"configuration key %v is not a string",
					childKey,
				)
			}

			childPath := key + "." + stringKey

			value, st := resolveValue(c, childPath, childValue)
			if !st.Ok() {
				return nil, st
			}

			resolved[stringKey] = value
		}

		return resolved, status.OkStatus()

	default:
		value, st := c.GetRaw(key)
		if !st.Ok() {
			return nil, st
		}

		return convertResolvedValue(key, original, value)
	}
}

func convertResolvedValue(key string, original, value any) (any, status.Status) {
	if original == nil || value == nil {
		return value, status.OkStatus()
	}

	if fmt.Sprintf("%T", original) == fmt.Sprintf("%T", value) {
		return value, status.OkStatus()
	}

	str, ok := value.(string)
	if !ok {
		return nil, status.InvalidArgumentErrorf(
			"configuration key '%s': cannot convert %T to %T",
			key,
			value,
			original,
		)
	}

	switch original.(type) {
	case bool:
		converted, err := strconv.ParseBool(str)
		if err != nil {
			return nil, status.InvalidArgumentErrorf(
				"configuration key '%s': invalid bool value %q",
				key,
				str,
			)
		}
		return converted, status.OkStatus()

	case int:
		converted, err := strconv.Atoi(str)
		if err != nil {
			return nil, status.InvalidArgumentErrorf(
				"configuration key '%s': invalid int value %q",
				key,
				str,
			)
		}
		return converted, status.OkStatus()

	case int64:
		converted, err := strconv.ParseInt(str, 10, 64)
		if err != nil {
			return nil, status.InvalidArgumentErrorf(
				"configuration key '%s': invalid int64 value %q",
				key,
				str,
			)
		}
		return converted, status.OkStatus()

	case float32:
		converted, err := strconv.ParseFloat(str, 32)
		if err != nil {
			return nil, status.InvalidArgumentErrorf(
				"configuration key '%s': invalid float32 value %q",
				key,
				str,
			)
		}
		return float32(converted), status.OkStatus()

	case float64:
		converted, err := strconv.ParseFloat(str, 64)
		if err != nil {
			return nil, status.InvalidArgumentErrorf(
				"configuration key '%s': invalid float64 value %q",
				key,
				str,
			)
		}
		return converted, status.OkStatus()

	case string:
		return str, status.OkStatus()

	default:
		return nil, status.InvalidArgumentErrorf(
			"configuration key '%s': unsupported conversion from %T to %T",
			key,
			value,
			original,
		)
	}
}
