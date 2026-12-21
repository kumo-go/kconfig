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

package kconfig

import (
	"strings"

	"github.com/kumo-go/kconfig/identity"
	"github.com/kumo-go/status"
)

// ConfigWriter holds a ConfigCore and exposes its write operations.
type ConfigWriter struct {
	core ConfigCore
}

// newConfigCoreWriter wraps a ConfigCore in a write handle.
func newConfigCoreWriter(c ConfigCore) *ConfigWriter {
	return &ConfigWriter{core: c}
}

// View returns a read-only view over the same underlying configuration.
func (c *ConfigWriter) View() *ConfigView {
	return newConfigCoreView(c.core)
}

///////////////////////////////////////////////////////////////////
// setters

// SetRaw assigns value to key without type conversion.
func (c *ConfigWriter) SetRaw(key string, value any) status.Status {
	return c.core.SetRaw(key, value)
}

// SetBool assigns a bool value to key.
func (c *ConfigWriter) SetBool(key string, value bool) status.Status {
	return c.core.SetBool(key, value)
}

// SetInt assigns an int value to key.
func (c *ConfigWriter) SetInt(key string, value int) status.Status {
	return c.core.SetInt(key, value)
}

// SetFloat assigns a float64 value to key.
func (c *ConfigWriter) SetFloat(key string, value float64) status.Status {
	return c.core.SetFloat(key, value)
}

// SetString assigns a string value to key.
func (c *ConfigWriter) SetString(key string, value string) status.Status {
	return c.core.SetString(key, value)
}

// SetRawSlice assigns a raw slice to key.
func (c *ConfigWriter) SetRawSlice(key string, value []any) status.Status {
	return c.core.SetRaw(key, value)
}

// SetBoolSlice assigns a bool slice to key.
func (c *ConfigWriter) SetBoolSlice(key string, value []bool) status.Status {
	return c.core.SetRaw(key, value)
}

// SetIntSlice assigns an int slice to key.
func (c *ConfigWriter) SetIntSlice(key string, value []int) status.Status {
	return c.core.SetRaw(key, value)
}

// SetFloatSlice assigns a float64 slice to key.
func (c *ConfigWriter) SetFloatSlice(key string, value []float64) status.Status {
	return c.core.SetRaw(key, value)
}

// SetStringSlice assigns a string slice to key.
func (c *ConfigWriter) SetStringSlice(key string, value []string) status.Status {
	return c.core.SetRaw(key, value)
}

// SetMap assigns a map to key.
func (c *ConfigWriter) SetMap(key string, value map[string]any) status.Status {
	return c.core.SetRaw(key, value)
}

// LoadString loads configuration data from the supplied string
// using the specified configuration type.
func (c *ConfigWriter) LoadString(content string, configType identity.ConfigType) status.Status {
	return c.core.LoadString(content, configType)
}

///////////////////////////////////////////////////////////////////
// environment settings

// BindEnv binds a configuration key to one or more environment variables.
// The first matching environment variable is used.
func (c *ConfigWriter) BindEnv(key string, envNames ...string) status.Status {
	return c.core.BindEnv(key, envNames...)
}

// SetEnvPrefix sets the prefix used when looking up environment variables.
func (c *ConfigWriter) SetEnvPrefix(prefix string) status.Status {
	return c.core.SetEnvPrefix(prefix)
}

// AutomaticEnv enables automatic environment variable lookup for
// configuration keys.
func (c *ConfigWriter) AutomaticEnv() status.Status {
	return c.core.AutomaticEnv()
}

// SetEnvKeyReplacer sets the replacer used to transform configuration keys
// into environment variable names.
func (c *ConfigWriter) SetEnvKeyReplacer(replacer *strings.Replacer) status.Status {
	return c.core.SetEnvKeyReplacer(replacer)
}

// AllowEmptyEnv controls whether empty environment variables are
// considered set.
func (c *ConfigWriter) AllowEmptyEnv(allow bool) status.Status {
	return c.core.AllowEmptyEnv(allow)
}

// CloneEnvSettings copies environment variable settings from src.
func (c *ConfigWriter) CloneEnvSettings(src ConfigCore) status.Status {
	return c.core.CloneEnvSettings(src)
}

///////////////////////////////////////////////////////////////////
// set if not exists

// SetRawIfNotExists assigns value to key only when key does not already exist.
// It returns AlreadyExists when key is present; otherwise it writes the value
// and returns OK.
func (c *ConfigWriter) SetRawIfNotExists(key string, value any) status.Status {
	if c.core.View().Exists(key) {
		return status.AlreadyExistsErrorf("key '%s' already exists", key)
	}

	return c.core.SetRaw(key, value)
}

// SetBoolIfNotExists assigns value to key only when key does not already exist.
// It returns AlreadyExists when key is present; otherwise it writes the value
// and returns OK.
func (c *ConfigWriter) SetBoolIfNotExists(key string, value bool) status.Status {
	if c.core.View().Exists(key) {
		return status.AlreadyExistsErrorf("key '%s' already exists", key)
	}

	return c.core.SetBool(key, value)
}

// SetIntIfNotExists assigns value to key only when key does not already exist.
// It returns AlreadyExists when key is present; otherwise it writes the value
// and returns OK.
func (c *ConfigWriter) SetIntIfNotExists(key string, value int) status.Status {
	if c.core.View().Exists(key) {
		return status.AlreadyExistsErrorf("key '%s' already exists", key)
	}

	return c.core.SetInt(key, value)
}

// SetFloatIfNotExists assigns value to key only when key does not already exist.
// It returns AlreadyExists when key is present; otherwise it writes the value
// and returns OK.
func (c *ConfigWriter) SetFloatIfNotExists(key string, value float64) status.Status {
	if c.core.View().Exists(key) {
		return status.AlreadyExistsErrorf("key '%s' already exists", key)
	}

	return c.core.SetFloat(key, value)
}

// SetStringIfNotExists assigns value to key only when key does not already exist.
// It returns AlreadyExists when key is present; otherwise it writes the value
// and returns OK.
func (c *ConfigWriter) SetStringIfNotExists(key string, value string) status.Status {
	if c.core.View().Exists(key) {
		return status.AlreadyExistsErrorf("key '%s' already exists", key)
	}

	return c.core.SetString(key, value)
}

// SetRawSliceIfNotExists assigns value to key only when key does not already exist.
// It returns AlreadyExists when key is present; otherwise it writes the value
// and returns OK.
func (c *ConfigWriter) SetRawSliceIfNotExists(key string, value []any) status.Status {
	if c.core.View().Exists(key) {
		return status.AlreadyExistsErrorf("key '%s' already exists", key)
	}

	return c.SetRawSlice(key, value)
}

// SetBoolSliceIfNotExists assigns value to key only when key does not already exist.
// It returns AlreadyExists when key is present; otherwise it writes the value
// and returns OK.
func (c *ConfigWriter) SetBoolSliceIfNotExists(key string, value []bool) status.Status {
	if c.core.View().Exists(key) {
		return status.AlreadyExistsErrorf("key '%s' already exists", key)
	}

	return c.SetBoolSlice(key, value)
}

// SetIntSliceIfNotExists assigns value to key only when key does not already exist.
// It returns AlreadyExists when key is present; otherwise it writes the value
// and returns OK.
func (c *ConfigWriter) SetIntSliceIfNotExists(key string, value []int) status.Status {
	if c.core.View().Exists(key) {
		return status.AlreadyExistsErrorf("key '%s' already exists", key)
	}

	return c.SetIntSlice(key, value)
}

// SetFloatSliceIfNotExists assigns value to key only when key does not already exist.
// It returns AlreadyExists when key is present; otherwise it writes the value
// and returns OK.
func (c *ConfigWriter) SetFloatSliceIfNotExists(key string, value []float64) status.Status {
	if c.core.View().Exists(key) {
		return status.AlreadyExistsErrorf("key '%s' already exists", key)
	}

	return c.SetFloatSlice(key, value)
}

// SetStringSliceIfNotExists assigns value to key only when key does not already exist.
// It returns AlreadyExists when key is present; otherwise it writes the value
// and returns OK.
func (c *ConfigWriter) SetStringSliceIfNotExists(key string, value []string) status.Status {
	if c.core.View().Exists(key) {
		return status.AlreadyExistsErrorf("key '%s' already exists", key)
	}

	return c.SetStringSlice(key, value)
}

// SetMapIfNotExists assigns value to key only when key does not already exist.
// It returns AlreadyExists when key is present; otherwise it writes the value
// and returns OK.
func (c *ConfigWriter) SetMapIfNotExists(key string, value map[string]any) status.Status {
	if c.core.View().Exists(key) {
		return status.AlreadyExistsErrorf("key '%s' already exists", key)
	}

	return c.SetMap(key, value)
}

///////////////////////////////////////////////////////////////////
// set if exists

// SetRawIfExists assigns value to key only when key already exists.
// It returns NotFound without writing when key is absent.
func (c *ConfigWriter) SetRawIfExists(key string, value any) status.Status {
	if !c.core.View().Exists(key) {
		return status.NotFoundErrorf("key '%s' does not exist", key)
	}

	return c.core.SetRaw(key, value)
}

// SetBoolIfExists assigns value to key only when key already exists.
// It returns NotFound without writing when key is absent.
func (c *ConfigWriter) SetBoolIfExists(key string, value bool) status.Status {
	if !c.core.View().Exists(key) {
		return status.NotFoundErrorf("key '%s' does not exist", key)
	}

	return c.core.SetBool(key, value)
}

// SetIntIfExists assigns value to key only when key already exists.
// It returns NotFound without writing when key is absent.
func (c *ConfigWriter) SetIntIfExists(key string, value int) status.Status {
	if !c.core.View().Exists(key) {
		return status.NotFoundErrorf("key '%s' does not exist", key)
	}

	return c.core.SetInt(key, value)
}

// SetFloatIfExists assigns value to key only when key already exists.
// It returns NotFound without writing when key is absent.
func (c *ConfigWriter) SetFloatIfExists(key string, value float64) status.Status {
	if !c.core.View().Exists(key) {
		return status.NotFoundErrorf("key '%s' does not exist", key)
	}

	return c.core.SetFloat(key, value)
}

// SetStringIfExists assigns value to key only when key already exists.
// It returns NotFound without writing when key is absent.
func (c *ConfigWriter) SetStringIfExists(key string, value string) status.Status {
	if !c.core.View().Exists(key) {
		return status.NotFoundErrorf("key '%s' does not exist", key)
	}

	return c.core.SetString(key, value)
}

// SetRawSliceIfExists assigns value to key only when key already exists.
// It returns NotFound without writing when key is absent.
func (c *ConfigWriter) SetRawSliceIfExists(key string, value []any) status.Status {
	if !c.core.View().Exists(key) {
		return status.NotFoundErrorf("key '%s' does not exist", key)
	}

	return c.SetRawSlice(key, value)
}

// SetBoolSliceIfExists assigns value to key only when key already exists.
// It returns NotFound without writing when key is absent.
func (c *ConfigWriter) SetBoolSliceIfExists(key string, value []bool) status.Status {
	if !c.core.View().Exists(key) {
		return status.NotFoundErrorf("key '%s' does not exist", key)
	}

	return c.SetBoolSlice(key, value)
}

// SetIntSliceIfExists assigns value to key only when key already exists.
// It returns NotFound without writing when key is absent.
func (c *ConfigWriter) SetIntSliceIfExists(key string, value []int) status.Status {
	if !c.core.View().Exists(key) {
		return status.NotFoundErrorf("key '%s' does not exist", key)
	}

	return c.SetIntSlice(key, value)
}

// SetFloatSliceIfExists assigns value to key only when key already exists.
// It returns NotFound without writing when key is absent.
func (c *ConfigWriter) SetFloatSliceIfExists(key string, value []float64) status.Status {
	if !c.core.View().Exists(key) {
		return status.NotFoundErrorf("key '%s' does not exist", key)
	}

	return c.SetFloatSlice(key, value)
}

// SetStringSliceIfExists assigns value to key only when key already exists.
// It returns NotFound without writing when key is absent.
func (c *ConfigWriter) SetStringSliceIfExists(key string, value []string) status.Status {
	if !c.core.View().Exists(key) {
		return status.NotFoundErrorf("key '%s' does not exist", key)
	}

	return c.SetStringSlice(key, value)
}

// SetMapIfExists assigns value to key only when key already exists.
// It returns NotFound without writing when key is absent.
func (c *ConfigWriter) SetMapIfExists(key string, value map[string]any) status.Status {
	if !c.core.View().Exists(key) {
		return status.NotFoundErrorf("key '%s' does not exist", key)
	}

	return c.SetMap(key, value)
}

///////////////////////////////////////////////////////////////////
// get and set

// GetAndSetRaw reads the current value associated with key and then assigns
// value to key unconditionally. It returns the value read before the write.
// If key does not exist, it writes value and returns nil with an OK status.
// If the read fails for any reason other than NotFound, it does not write
// value and returns the read error.
func (c *ConfigWriter) GetAndSetRaw(key string, value any) (any, status.Status) {
	old, st := c.View().GetRaw(key)
	if !st.Ok() && !st.IsNotFoundError() {
		return nil, st
	}

	if st := c.core.SetRaw(key, value); !st.Ok() {
		return nil, st
	}
	return old, status.OkStatus()
}

// GetAndSetBool reads the current bool value associated with key and then
// assigns value to key unconditionally. It returns the value read before the
// write. If key does not exist, it writes value and returns false with an OK
// status. If the read fails for any reason other than NotFound, it does not
// write value and returns the read error.
func (c *ConfigWriter) GetAndSetBool(key string, value bool) (bool, status.Status) {
	old, st := c.View().GetBool(key)
	if !st.Ok() && !st.IsNotFoundError() {
		return false, st
	}

	if st := c.core.SetBool(key, value); !st.Ok() {
		return false, st
	}
	return old, status.OkStatus()
}

// GetAndSetInt reads the current int value associated with key and then
// assigns value to key unconditionally. It returns the value read before the
// write. If key does not exist, it writes value and returns 0 with an OK
// status. If the read fails for any reason other than NotFound, it does not
// write value and returns the read error.
func (c *ConfigWriter) GetAndSetInt(key string, value int) (int, status.Status) {
	old, st := c.View().GetInt(key)
	if !st.Ok() && !st.IsNotFoundError() {
		return 0, st
	}

	if st := c.core.SetInt(key, value); !st.Ok() {
		return 0, st
	}
	return old, status.OkStatus()
}

// GetAndSetFloat reads the current float64 value associated with key and then
// assigns value to key unconditionally. It returns the value read before the
// write. If key does not exist, it writes value and returns 0 with an OK
// status. If the read fails for any reason other than NotFound, it does not
// write value and returns the read error.
func (c *ConfigWriter) GetAndSetFloat(key string, value float64) (float64, status.Status) {
	old, st := c.View().GetFloat(key)
	if !st.Ok() && !st.IsNotFoundError() {
		return 0, st
	}

	if st := c.core.SetFloat(key, value); !st.Ok() {
		return 0, st
	}
	return old, status.OkStatus()
}

// GetAndSetString reads the current string value associated with key and then
// assigns value to key unconditionally. It returns the value read before the
// write. If key does not exist, it writes value and returns an empty string
// with an OK status. If the read fails for any reason other than NotFound,
// it does not write value and returns the read error.
func (c *ConfigWriter) GetAndSetString(key string, value string) (string, status.Status) {
	old, st := c.View().GetString(key)
	if !st.Ok() && !st.IsNotFoundError() {
		return "", st
	}

	if st := c.core.SetString(key, value); !st.Ok() {
		return "", st
	}
	return old, status.OkStatus()
}

///////////////////////////////////////////////////////////////////
// bind or die

// BindEnvOrDie binds a configuration key to environment variables.
// It panics if the operation fails.
func (c *ConfigWriter) BindEnvOrDie(key string, envName string) {
	if st := c.BindEnv(key, envName); !st.Ok() {
		panic(st)
	}
}
