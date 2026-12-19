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

import "github.com/kumo-go/status"

// ConfigView provides read-only access to a configuration.
type ConfigView interface {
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

	// Dump writes the configuration to path and returns the operation status.
	Dump(path string) status.Status

	// ToString returns a string representation of the configuration.
	ToString() string

	// ContainPrefix reports whether the configuration contains any key
	// beginning with prefix.
	ContainPrefix(prefix string) bool

	// Sub returns the configuration view rooted at key.
	Sub(key string) Config

	// Clone creates an independent copy of this configuration.
	//
	// The returned configuration has the same configuration values as the
	// original, but subsequent changes to either configuration do not affect
	// the other.
	Clone() Config
}

// Config provides read and write access to a configuration.
type Config interface {
	ConfigView

	// View returns a read-only view of the configuration.
	View() ConfigView

	// LoadFile loads configuration data from the file at path.
	LoadFile(path string) status.Status

	// LoadString loads configuration data from the supplied string.
	LoadString(path string) status.Status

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

	// Observe starts watching path for changes. After each detected
	// change the underlying configuration is reloaded and registered
	// file-change callbacks are invoked.
	Observe(path string) status.Status

	// Unobserve stops watching and releases watcher resources.
	Unobserve() status.Status

	// OnFileChange registers cb as a file-change callback. Callbacks
	// are invoked after a watched file changed and the configuration
	// was reloaded. Register callbacks before calling Observe.
	OnFileChange(cb func())
}

// ConfigHelper provides convenience methods for Config implementations.
//
// Embed *ConfigHelper in a concrete Config implementation and initialize its
// Config field with that implementation. The helper methods delegate reads
// and writes to the embedded Config.
type ConfigHelper struct {
	Config
}

func (c *ConfigHelper) Clone() Config {
	if c == nil || c.Config == nil {
		return nil
	}

	cloned := c.Config.Clone()
	if cloned == nil {
		return nil
	}

	return &ConfigHelper{
		Config: cloned,
	}
}

// SetRawIfNotExists assigns value to key only when key does not already exist.
// It returns AlreadyExists when key is present; otherwise it writes the value
// and returns OK.
func (c *ConfigHelper) SetRawIfNotExists(key string, value any) status.Status {
	if c.Config.View().Exists(key) {
		return status.AlreadyExistsErrorf("key '%s' already exists", key)
	}

	c.Config.SetRaw(key, value)
	return status.OkStatus()
}

// SetBoolIfNotExists assigns value to key only when key does not already exist.
// It returns AlreadyExists when key is present; otherwise it writes the value
// and returns OK.
func (c *ConfigHelper) SetBoolIfNotExists(key string, value bool) status.Status {
	if c.Config.View().Exists(key) {
		return status.AlreadyExistsErrorf("key '%s' already exists", key)
	}

	c.Config.SetBool(key, value)
	return status.OkStatus()
}

// SetIntIfNotExists assigns value to key only when key does not already exist.
// It returns AlreadyExists when key is present; otherwise it writes the value
// and returns OK.
func (c *ConfigHelper) SetIntIfNotExists(key string, value int) status.Status {
	if c.Config.View().Exists(key) {
		return status.AlreadyExistsErrorf("key '%s' already exists", key)
	}

	c.Config.SetInt(key, value)
	return status.OkStatus()
}

// SetFloatIfNotExists assigns value to key only when key does not already exist.
// It returns AlreadyExists when key is present; otherwise it writes the value
// and returns OK.
func (c *ConfigHelper) SetFloatIfNotExists(key string, value float64) status.Status {
	if c.Config.View().Exists(key) {
		return status.AlreadyExistsErrorf("key '%s' already exists", key)
	}

	c.Config.SetFloat(key, value)
	return status.OkStatus()
}

// SetStringIfNotExists assigns value to key only when key does not already exist.
// It returns AlreadyExists when key is present; otherwise it writes the value
// and returns OK.
func (c *ConfigHelper) SetStringIfNotExists(key string, value string) status.Status {
	if c.Config.View().Exists(key) {
		return status.AlreadyExistsErrorf("key '%s' already exists", key)
	}

	c.Config.SetString(key, value)
	return status.OkStatus()
}

// SetRawIfExists assigns value to key only when key already exists.
// It returns NotFound without writing when key is absent.
func (c *ConfigHelper) SetRawIfExists(key string, value any) status.Status {
	if !c.Config.View().Exists(key) {
		return status.NotFoundErrorf("key '%s' does not exist", key)
	}

	c.Config.SetRaw(key, value)
	return status.OkStatus()
}

// SetBoolIfExists assigns value to key only when key already exists.
// It returns NotFound without writing when key is absent.
func (c *ConfigHelper) SetBoolIfExists(key string, value bool) status.Status {
	if !c.Config.View().Exists(key) {
		return status.NotFoundErrorf("key '%s' does not exist", key)
	}

	c.Config.SetBool(key, value)
	return status.OkStatus()
}

// SetIntIfExists assigns value to key only when key already exists.
// It returns NotFound without writing when key is absent.
func (c *ConfigHelper) SetIntIfExists(key string, value int) status.Status {
	if !c.Config.View().Exists(key) {
		return status.NotFoundErrorf("key '%s' does not exist", key)
	}

	c.Config.SetInt(key, value)
	return status.OkStatus()
}

// SetFloatIfExists assigns value to key only when key already exists.
// It returns NotFound without writing when key is absent.
func (c *ConfigHelper) SetFloatIfExists(key string, value float64) status.Status {
	if !c.Config.View().Exists(key) {
		return status.NotFoundErrorf("key '%s' does not exist", key)
	}

	c.Config.SetFloat(key, value)
	return status.OkStatus()
}

// SetStringIfExists assigns value to key only when key already exists.
// It returns NotFound without writing when key is absent.
func (c *ConfigHelper) SetStringIfExists(key string, value string) status.Status {
	if !c.Config.View().Exists(key) {
		return status.NotFoundErrorf("key '%s' does not exist", key)
	}

	c.Config.SetString(key, value)
	return status.OkStatus()
}

// GetRawOrDefault returns the value associated with key, or defaultValue
// when the read returns any non-OK status.
func (c *ConfigHelper) GetRawOrDefault(key string, defaultValue any) any {
	value, err := c.Config.GetRaw(key)
	if !err.Ok() {
		return defaultValue
	}
	return value
}

// GetBoolOrDefault returns the bool value associated with key, or defaultValue
// when the read returns any non-OK status.
func (c *ConfigHelper) GetBoolOrDefault(key string, defaultValue bool) bool {
	value, err := c.Config.GetBool(key)
	if !err.Ok() {
		return defaultValue
	}
	return value
}

// GetIntOrDefault returns the int value associated with key, or defaultValue
// when the read returns any non-OK status.
func (c *ConfigHelper) GetIntOrDefault(key string, defaultValue int) int {
	value, err := c.Config.GetInt(key)
	if !err.Ok() {
		return defaultValue
	}
	return value
}

// GetFloatOrDefault returns the float64 value associated with key, or defaultValue
// when the read returns any non-OK status.
func (c *ConfigHelper) GetFloatOrDefault(key string, defaultValue float64) float64 {
	value, err := c.Config.GetFloat(key)
	if !err.Ok() {
		return defaultValue
	}
	return value
}

// GetStringOrDefault returns the string value associated with key, or defaultValue
// when the read returns any non-OK status.
func (c *ConfigHelper) GetStringOrDefault(key string, defaultValue string) string {
	value, err := c.Config.GetString(key)
	if !err.Ok() {
		return defaultValue
	}
	return value
}

// GetRawOrDie returns the value associated with key.
// It panics with the returned status if the value cannot be read.
func (c *ConfigHelper) GetRawOrDie(key string) any {
	value, err := c.Config.GetRaw(key)
	if !err.Ok() {
		panic(err)
	}
	return value
}

// GetBoolOrDie returns the bool value associated with key.
// It panics with the returned status if the value cannot be read.
func (c *ConfigHelper) GetBoolOrDie(key string) bool {
	value, err := c.Config.GetBool(key)
	if !err.Ok() {
		panic(err)
	}
	return value
}

// GetIntOrDie returns the int value associated with key.
// It panics with the returned status if the value cannot be read.
func (c *ConfigHelper) GetIntOrDie(key string) int {
	value, err := c.Config.GetInt(key)
	if !err.Ok() {
		panic(err)
	}
	return value
}

// GetFloatOrDie returns the float64 value associated with key.
// It panics with the returned status if the value cannot be read.
func (c *ConfigHelper) GetFloatOrDie(key string) float64 {
	value, err := c.Config.GetFloat(key)
	if !err.Ok() {
		panic(err)
	}
	return value
}

// GetStringOrDie returns the string value associated with key.
// It panics with the returned status if the value cannot be read.
func (c *ConfigHelper) GetStringOrDie(key string) string {
	value, err := c.Config.GetString(key)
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
	old, err := c.Config.GetRaw(key)
	if !err.Ok() && !err.IsNotFoundError() {
		return nil, err
	}

	c.Config.SetRaw(key, value)
	return old, status.OkStatus()
}

// GetAndSetBool reads the current bool value associated with key and then
// assigns value to key unconditionally. It returns the value read before the
// write. If key does not exist, it writes value and returns false with an OK
// status. If the read fails for any reason other than NotFound, it does not
// write value and returns the read error.
func (c *ConfigHelper) GetAndSetBool(key string, value bool) (bool, status.Status) {
	old, err := c.Config.GetBool(key)
	if !err.Ok() && !err.IsNotFoundError() {
		return false, err
	}

	c.Config.SetBool(key, value)
	return old, status.OkStatus()
}

// GetAndSetInt reads the current int value associated with key and then
// assigns value to key unconditionally. It returns the value read before the
// write. If key does not exist, it writes value and returns 0 with an OK
// status. If the read fails for any reason other than NotFound, it does not
// write value and returns the read error.
func (c *ConfigHelper) GetAndSetInt(key string, value int) (int, status.Status) {
	old, err := c.Config.GetInt(key)
	if !err.Ok() && !err.IsNotFoundError() {
		return 0, err
	}

	c.Config.SetInt(key, value)
	return old, status.OkStatus()
}

// GetAndSetFloat reads the current float64 value associated with key and then
// assigns value to key unconditionally. It returns the value read before the
// write. If key does not exist, it writes value and returns 0 with an OK
// status. If the read fails for any reason other than NotFound, it does not
// write value and returns the read error.
func (c *ConfigHelper) GetAndSetFloat(key string, value float64) (float64, status.Status) {
	old, err := c.Config.GetFloat(key)
	if !err.Ok() && !err.IsNotFoundError() {
		return 0, err
	}

	c.Config.SetFloat(key, value)
	return old, status.OkStatus()
}

// GetAndSetString reads the current string value associated with key and then
// assigns value to key unconditionally. It returns the value read before the
// write. If key does not exist, it writes value and returns an empty string
// with an OK status. If the read fails for any reason other than NotFound,
// it does not write value and returns the read error.
func (c *ConfigHelper) GetAndSetString(key string, value string) (string, status.Status) {
	old, err := c.Config.GetString(key)
	if !err.Ok() && !err.IsNotFoundError() {
		return "", err
	}

	c.Config.SetString(key, value)
	return old, status.OkStatus()
}
