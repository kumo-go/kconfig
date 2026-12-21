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

// Config provides read and write access to a configuration.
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

	// Resolve recursively resolves the value associated with key,
	// converting environment variable values to the types of their
	// original configuration values.
	Resolve(key string) (any, status.Status)

	// ResolveAll resolves all settings, including environment variable
	// overrides.
	ResolveAll() (any, status.Status)

	// ResolveAllWithoutEnv resolves all settings without applying
	// environment variable overrides.
	ResolveAllWithoutEnv() (any, status.Status)

	// View returns a read-only view of the configuration.
	View() ConfigViewCore

	// LoadString loads configuration data from the supplied string
	// using the specified configuration type.
	LoadString(content string, configType identity.ConfigType) status.Status

	// SetRaw assigns value to key without type conversion.
	SetRaw(key string, a any)

	// SetBool assigns a bool value to key.
	SetBool(key string, bool2 bool)

	// SetInt assigns an int value to key.
	SetInt(key string, v int)

	// SetFloat assigns a float64 value to key.
	SetFloat(key string, v float64)

	// SetString assigns a string value to key.
	SetString(key string, v string)

	// BindEnv binds a configuration key to one or more environment variables.
	// The first matching environment variable is used.
	BindEnv(key string, envNames ...string) status.Status

	// SetEnvPrefix sets the prefix used when looking up environment variables.
	SetEnvPrefix(prefix string)

	// AutomaticEnv enables automatic environment variable lookup for configuration keys.
	AutomaticEnv()

	// SetEnvKeyReplacer sets the replacer used to transform configuration keys
	// into environment variable names.
	SetEnvKeyReplacer(replacer *strings.Replacer)

	// AllowEmptyEnv controls whether empty environment variables are considered set.
	AllowEmptyEnv(allow bool)

	// CloneEnvSettings copies environment variable settings from src.
	CloneEnvSettings(src ConfigCore)
}

// SetRawIfNotExists assigns value to key only when key does not already exist.
// It returns AlreadyExists when key is present; otherwise it writes the value
// and returns OK.
func (c *ConfigHelper) SetRawIfNotExists(key string, value any) status.Status {
	if c.ConfigCore.View().Exists(key) {
		return status.AlreadyExistsErrorf("key '%s' already exists", key)
	}

	c.ConfigCore.SetRaw(key, value)
	return status.OkStatus()
}

// SetBoolIfNotExists assigns value to key only when key does not already exist.
// It returns AlreadyExists when key is present; otherwise it writes the value
// and returns OK.
func (c *ConfigHelper) SetBoolIfNotExists(key string, value bool) status.Status {
	if c.ConfigCore.View().Exists(key) {
		return status.AlreadyExistsErrorf("key '%s' already exists", key)
	}

	c.ConfigCore.SetBool(key, value)
	return status.OkStatus()
}

// SetIntIfNotExists assigns value to key only when key does not already exist.
// It returns AlreadyExists when key is present; otherwise it writes the value
// and returns OK.
func (c *ConfigHelper) SetIntIfNotExists(key string, value int) status.Status {
	if c.ConfigCore.View().Exists(key) {
		return status.AlreadyExistsErrorf("key '%s' already exists", key)
	}

	c.ConfigCore.SetInt(key, value)
	return status.OkStatus()
}

// SetFloatIfNotExists assigns value to key only when key does not already exist.
// It returns AlreadyExists when key is present; otherwise it writes the value
// and returns OK.
func (c *ConfigHelper) SetFloatIfNotExists(key string, value float64) status.Status {
	if c.ConfigCore.View().Exists(key) {
		return status.AlreadyExistsErrorf("key '%s' already exists", key)
	}

	c.ConfigCore.SetFloat(key, value)
	return status.OkStatus()
}

// SetStringIfNotExists assigns value to key only when key does not already exist.
// It returns AlreadyExists when key is present; otherwise it writes the value
// and returns OK.
func (c *ConfigHelper) SetStringIfNotExists(key string, value string) status.Status {
	if c.ConfigCore.View().Exists(key) {
		return status.AlreadyExistsErrorf("key '%s' already exists", key)
	}

	c.ConfigCore.SetString(key, value)
	return status.OkStatus()
}

// SetRawIfExists assigns value to key only when key already exists.
// It returns NotFound without writing when key is absent.
func (c *ConfigHelper) SetRawIfExists(key string, value any) status.Status {
	if !c.ConfigCore.View().Exists(key) {
		return status.NotFoundErrorf("key '%s' does not exist", key)
	}

	c.ConfigCore.SetRaw(key, value)
	return status.OkStatus()
}

// SetBoolIfExists assigns value to key only when key already exists.
// It returns NotFound without writing when key is absent.
func (c *ConfigHelper) SetBoolIfExists(key string, value bool) status.Status {
	if !c.ConfigCore.View().Exists(key) {
		return status.NotFoundErrorf("key '%s' does not exist", key)
	}

	c.ConfigCore.SetBool(key, value)
	return status.OkStatus()
}

// SetIntIfExists assigns value to key only when key already exists.
// It returns NotFound without writing when key is absent.
func (c *ConfigHelper) SetIntIfExists(key string, value int) status.Status {
	if !c.ConfigCore.View().Exists(key) {
		return status.NotFoundErrorf("key '%s' does not exist", key)
	}

	c.ConfigCore.SetInt(key, value)
	return status.OkStatus()
}

// SetFloatIfExists assigns value to key only when key already exists.
// It returns NotFound without writing when key is absent.
func (c *ConfigHelper) SetFloatIfExists(key string, value float64) status.Status {
	if !c.ConfigCore.View().Exists(key) {
		return status.NotFoundErrorf("key '%s' does not exist", key)
	}

	c.ConfigCore.SetFloat(key, value)
	return status.OkStatus()
}

// SetStringIfExists assigns value to key only when key already exists.
// It returns NotFound without writing when key is absent.
func (c *ConfigHelper) SetStringIfExists(key string, value string) status.Status {
	if !c.ConfigCore.View().Exists(key) {
		return status.NotFoundErrorf("key '%s' does not exist", key)
	}

	c.ConfigCore.SetString(key, value)
	return status.OkStatus()
}

// GetRawOrDefault returns the value associated with key, or defaultValue
// when the read returns any non-OK status.
func (c *ConfigHelper) GetRawOrDefault(key string, defaultValue any) any {
	value, err := c.ConfigCore.GetRaw(key)
	if !err.Ok() {
		return defaultValue
	}
	return value
}

// GetBoolOrDefault returns the bool value associated with key, or defaultValue
// when the read returns any non-OK status.
func (c *ConfigHelper) GetBoolOrDefault(key string, defaultValue bool) bool {
	value, err := c.ConfigCore.GetBool(key)
	if !err.Ok() {
		return defaultValue
	}
	return value
}

// GetIntOrDefault returns the int value associated with key, or defaultValue
// when the read returns any non-OK status.
func (c *ConfigHelper) GetIntOrDefault(key string, defaultValue int) int {
	value, err := c.ConfigCore.GetInt(key)
	if !err.Ok() {
		return defaultValue
	}
	return value
}

// GetFloatOrDefault returns the float64 value associated with key, or defaultValue
// when the read returns any non-OK status.
func (c *ConfigHelper) GetFloatOrDefault(key string, defaultValue float64) float64 {
	value, err := c.ConfigCore.GetFloat(key)
	if !err.Ok() {
		return defaultValue
	}
	return value
}

// GetStringOrDefault returns the string value associated with key, or defaultValue
// when the read returns any non-OK status.
func (c *ConfigHelper) GetStringOrDefault(key string, defaultValue string) string {
	value, err := c.ConfigCore.GetString(key)
	if !err.Ok() {
		return defaultValue
	}
	return value
}

// GetRawOrDie returns the value associated with key.
// It panics with the returned status if the value cannot be read.
func (c *ConfigHelper) GetRawOrDie(key string) any {
	value, err := c.ConfigCore.GetRaw(key)
	if !err.Ok() {
		panic(err)
	}
	return value
}

// GetBoolOrDie returns the bool value associated with key.
// It panics with the returned status if the value cannot be read.
func (c *ConfigHelper) GetBoolOrDie(key string) bool {
	value, err := c.ConfigCore.GetBool(key)
	if !err.Ok() {
		panic(err)
	}
	return value
}

// GetIntOrDie returns the int value associated with key.
// It panics with the returned status if the value cannot be read.
func (c *ConfigHelper) GetIntOrDie(key string) int {
	value, err := c.ConfigCore.GetInt(key)
	if !err.Ok() {
		panic(err)
	}
	return value
}

// GetFloatOrDie returns the float64 value associated with key.
// It panics with the returned status if the value cannot be read.
func (c *ConfigHelper) GetFloatOrDie(key string) float64 {
	value, err := c.ConfigCore.GetFloat(key)
	if !err.Ok() {
		panic(err)
	}
	return value
}

// GetStringOrDie returns the string value associated with key.
// It panics with the returned status if the value cannot be read.
func (c *ConfigHelper) GetStringOrDie(key string) string {
	value, err := c.ConfigCore.GetString(key)
	if !err.Ok() {
		panic(err)
	}
	return value
}

// GetAndSetRaw reads the current value associated with key and then assigns
// value to key unconditionally. It returns the value read before the write.
// If key does not exist, it writes value and returns nil with an OK status.
// If the read fails for any reason other than NotFound, it does not write
// value and returns the read error.
func (c *ConfigHelper) GetAndSetRaw(key string, value any) (any, status.Status) {
	old, err := c.ConfigCore.GetRaw(key)
	if !err.Ok() && !err.IsNotFoundError() {
		return nil, err
	}

	c.ConfigCore.SetRaw(key, value)
	return old, status.OkStatus()
}

// GetAndSetBool reads the current bool value associated with key and then
// assigns value to key unconditionally. It returns the value read before the
// write. If key does not exist, it writes value and returns false with an OK
// status. If the read fails for any reason other than NotFound, it does not
// write value and returns the read error.
func (c *ConfigHelper) GetAndSetBool(key string, value bool) (bool, status.Status) {
	old, err := c.ConfigCore.GetBool(key)
	if !err.Ok() && !err.IsNotFoundError() {
		return false, err
	}

	c.ConfigCore.SetBool(key, value)
	return old, status.OkStatus()
}

// GetAndSetInt reads the current int value associated with key and then
// assigns value to key unconditionally. It returns the value read before the
// write. If key does not exist, it writes value and returns 0 with an OK
// status. If the read fails for any reason other than NotFound, it does not
// write value and returns the read error.
func (c *ConfigHelper) GetAndSetInt(key string, value int) (int, status.Status) {
	old, err := c.ConfigCore.GetInt(key)
	if !err.Ok() && !err.IsNotFoundError() {
		return 0, err
	}

	c.ConfigCore.SetInt(key, value)
	return old, status.OkStatus()
}

// GetAndSetFloat reads the current float64 value associated with key and then
// assigns value to key unconditionally. It returns the value read before the
// write. If key does not exist, it writes value and returns 0 with an OK
// status. If the read fails for any reason other than NotFound, it does not
// write value and returns the read error.
func (c *ConfigHelper) GetAndSetFloat(key string, value float64) (float64, status.Status) {
	old, err := c.ConfigCore.GetFloat(key)
	if !err.Ok() && !err.IsNotFoundError() {
		return 0, err
	}

	c.ConfigCore.SetFloat(key, value)
	return old, status.OkStatus()
}

// GetAndSetString reads the current string value associated with key and then
// assigns value to key unconditionally. It returns the value read before the
// write. If key does not exist, it writes value and returns an empty string
// with an OK status. If the read fails for any reason other than NotFound,
// it does not write value and returns the read error.
func (c *ConfigHelper) GetAndSetString(key string, value string) (string, status.Status) {
	old, err := c.ConfigCore.GetString(key)
	if !err.Ok() && !err.IsNotFoundError() {
		return "", err
	}

	c.ConfigCore.SetString(key, value)
	return old, status.OkStatus()
}

// Resolve recursively resolves the configuration value associated with key.
// Environment variable values are converted to the types of their original
// configuration values.
func (c *ConfigHelper) Resolve(key string) (any, status.Status) {
	value, st := c.ConfigCore.GetRaw(key)
	if !st.Ok() {
		return nil, st
	}

	return c.resolveValue(key, value)
}

// ResolveAll resolves all settings, including environment variable
// overrides.
func (c *ConfigHelper) ResolveAll() (any, status.Status) {
	value, st := c.ConfigCore.AllSettings()
	if !st.Ok() {
		return nil, st
	}

	return c.resolveValue("", value)
}

// ResolveAllWithoutEnv resolves all settings without applying
// environment variable overrides.
func (c *ConfigHelper) ResolveAllWithoutEnv() (any, status.Status) {
	value, st := c.ConfigCore.AllSettingsWithoutEnv()
	if !st.Ok() {
		return nil, st
	}

	return c.resolveValue("", value)
}

func (c *ConfigHelper) resolveValue(key string, original any) (any, status.Status) {
	return resolveValue(c.ConfigCore, key, original)
}

// resolveValue recursively resolves configuration values, converting
// environment variable values to the types of their original
// configuration values using the GetRaw semantics of c.
func resolveValue(c ConfigViewCore, key string, original any) (any, status.Status) {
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
