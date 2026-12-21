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
	"github.com/kumo-go/kconfig/identity"
	"github.com/kumo-go/status"
	"github.com/spf13/cast"
)

// ConfigView holds a ConfigCore and exposes its read operations.
type ConfigView struct {
	core ConfigCore
}

// newConfigCoreView wraps a ConfigCore in a read-only view.
func newConfigCoreView(c ConfigCore) *ConfigView {
	return &ConfigView{core: c}
}

// Name returns the name of the configuration.
func (c *ConfigView) Name() string {
	return c.core.Name()
}

// Type returns the configuration format.
func (c *ConfigView) Type() identity.ConfigType {
	return c.core.Type()
}

// GetRaw returns the value associated with key without converting its type.
// It returns a non-OK status if the key does not exist or cannot be read.
func (c *ConfigView) GetRaw(key string) (any, status.Status) {
	return c.core.GetRaw(key)
}

// GetBool returns the value associated with key as a bool.
// It returns a non-OK status if the key does not exist or cannot be converted.
func (c *ConfigView) GetBool(key string) (bool, status.Status) {
	return c.core.GetBool(key)
}

// GetInt returns the value associated with key as an int.
// It returns a non-OK status if the key does not exist or cannot be converted.
func (c *ConfigView) GetInt(key string) (int, status.Status) {
	return c.core.GetInt(key)
}

// GetFloat returns the value associated with key as a float64.
// It returns a non-OK status if the key does not exist or cannot be converted.
func (c *ConfigView) GetFloat(key string) (float64, status.Status) {
	return c.core.GetFloat(key)
}

// GetString returns the value associated with key as a string.
// It returns a non-OK status if the key does not exist or cannot be converted.
func (c *ConfigView) GetString(key string) (string, status.Status) {
	return c.core.GetString(key)
}

// GetRawSlice returns the value associated with key as a slice of raw values.
// It returns a non-OK status if the key does not exist or cannot be converted.
func (c *ConfigView) GetRawSlice(key string) ([]any, status.Status) {
	return getSlice(c, key, cast.ToSliceE)
}

// GetBoolSlice returns the value associated with key as a slice of bools.
// It returns a non-OK status if the key does not exist or cannot be converted.
func (c *ConfigView) GetBoolSlice(key string) ([]bool, status.Status) {
	return getSlice(c, key, cast.ToBoolSliceE)
}

// GetIntSlice returns the value associated with key as a slice of ints.
// It returns a non-OK status if the key does not exist or cannot be converted.
func (c *ConfigView) GetIntSlice(key string) ([]int, status.Status) {
	return getSlice(c, key, cast.ToIntSliceE)
}

// GetFloatSlice returns the value associated with key as a slice of float64s.
// It returns a non-OK status if the key does not exist or cannot be converted.
func (c *ConfigView) GetFloatSlice(key string) ([]float64, status.Status) {
	return getSlice(c, key, cast.ToFloat64SliceE)
}

// GetStringSlice returns the value associated with key as a slice of strings.
// It returns a non-OK status if the key does not exist or cannot be converted.
func (c *ConfigView) GetStringSlice(key string) ([]string, status.Status) {
	return getSlice(c, key, cast.ToStringSliceE)
}

// GetMap returns the value associated with key as a map.
// It returns a non-OK status if the key does not exist or cannot be converted.
func (c *ConfigView) GetMap(key string) (map[string]any, status.Status) {
	value, st := c.GetRaw(key)
	if !st.Ok() {
		return nil, st
	}

	result, err := cast.ToStringMapE(value)
	if err != nil {
		return nil, status.InvalidArgumentErrorf(
			"convert key %q to map: %v",
			key,
			err,
		)
	}

	return result, status.OkStatus()
}

func getSlice[T any](
	c *ConfigView,
	key string,
	convert func(any) ([]T, error),
) ([]T, status.Status) {
	value, st := c.GetRaw(key)
	if !st.Ok() {
		return nil, st
	}

	result, err := convert(value)
	if err != nil {
		return nil, status.InvalidArgumentErrorf(
			"convert key %q to slice: %v",
			key,
			err,
		)
	}

	return result, status.OkStatus()
}

// Exists reports whether key exists in the configuration.
func (c *ConfigView) Exists(key string) bool {
	return c.core.Exists(key)
}

// ContainPrefix reports whether the configuration contains any key
// beginning with prefix.
func (c *ConfigView) ContainPrefix(prefix string) bool {
	return c.core.ContainPrefix(prefix)
}

// Dump serializes the configuration using the specified configuration type.
// It returns the serialized content and operation status.
func (c *ConfigView) Dump(configType identity.ConfigType) (string, status.Status) {
	return c.core.Dump(configType)
}

// ToString returns a string representation of the configuration.
func (c *ConfigView) ToString() string {
	return c.core.ToString()
}

// Sub returns the configuration view rooted at key.
func (c *ConfigView) Sub(key string) ConfigCore {
	return c.core.Sub(key)
}

// AllSettings returns all configuration settings, resolving environment
// variable overrides.
func (c *ConfigView) AllSettings() (map[string]any, status.Status) {
	return c.core.AllSettings()
}

// AllSettingsWithoutEnv returns all configuration settings without
// resolving environment variable overrides.
func (c *ConfigView) AllSettingsWithoutEnv() (map[string]any, status.Status) {
	return c.core.AllSettingsWithoutEnv()
}

// Clone creates an independent copy of this configuration.
//
// The returned configuration has the same configuration values as the
// original, but subsequent changes to either configuration do not affect
// the other.
func (c *ConfigView) Clone() ConfigCore {
	if c == nil || c.core == nil {
		return nil
	}

	cloned := c.core.Clone()
	if cloned == nil {
		return nil
	}

	return cloned
}

// View returns a read-only view over the same underlying configuration.
func (c *ConfigView) View() *ConfigView {
	return newConfigCoreView(c.core)
}

///////////////////////////////////////////////////////////////////
// resolve

// Resolve recursively resolves the value associated with key,
// converting environment variable values to the types of their
// original configuration values.
func (c *ConfigView) Resolve(key string) (any, status.Status) {
	value, st := c.GetRaw(key)
	if !st.Ok() {
		return nil, st
	}

	return resolveValue(c, key, value)
}

// ResolveAll resolves all settings, including environment variable
// overrides.
func (c *ConfigView) ResolveAll() (any, status.Status) {
	value, st := c.AllSettings()
	if !st.Ok() {
		return nil, st
	}

	return resolveValue(c, "", value)
}

// ResolveAllWithoutEnv resolves all settings without applying
// environment variable overrides.
func (c *ConfigView) ResolveAllWithoutEnv() (any, status.Status) {
	value, st := c.AllSettingsWithoutEnv()
	if !st.Ok() {
		return nil, st
	}

	return resolveValue(c, "", value)
}

///////////////////////////////////////////////////////////////////
// getters or die

// GetRawOrDie returns the value associated with key.
// It panics with the returned status if the value cannot be read.
func (c *ConfigView) GetRawOrDie(key string) any {
	value, st := c.GetRaw(key)
	if !st.Ok() {
		panic(st)
	}
	return value
}

// GetBoolOrDie returns the bool value associated with key.
// It panics with the returned status if the value cannot be read.
func (c *ConfigView) GetBoolOrDie(key string) bool {
	value, st := c.GetBool(key)
	if !st.Ok() {
		panic(st)
	}
	return value
}

// GetIntOrDie returns the int value associated with key.
// It panics with the returned status if the value cannot be read.
func (c *ConfigView) GetIntOrDie(key string) int {
	value, st := c.GetInt(key)
	if !st.Ok() {
		panic(st)
	}
	return value
}

// GetFloatOrDie returns the float64 value associated with key.
// It panics with the returned status if the value cannot be read.
func (c *ConfigView) GetFloatOrDie(key string) float64 {
	value, st := c.GetFloat(key)
	if !st.Ok() {
		panic(st)
	}
	return value
}

// GetStringOrDie returns the string value associated with key.
// It panics with the returned status if the value cannot be read.
func (c *ConfigView) GetStringOrDie(key string) string {
	value, st := c.GetString(key)
	if !st.Ok() {
		panic(st)
	}
	return value
}

// GetRawSliceOrDie returns the raw slice associated with key.
// It panics with the returned status if the value cannot be read.
func (c *ConfigView) GetRawSliceOrDie(key string) []any {
	value, st := c.GetRawSlice(key)
	if !st.Ok() {
		panic(st)
	}
	return value
}

// GetBoolSliceOrDie returns the bool slice associated with key.
// It panics with the returned status if the value cannot be read.
func (c *ConfigView) GetBoolSliceOrDie(key string) []bool {
	value, st := c.GetBoolSlice(key)
	if !st.Ok() {
		panic(st)
	}
	return value
}

// GetIntSliceOrDie returns the int slice associated with key.
// It panics with the returned status if the value cannot be read.
func (c *ConfigView) GetIntSliceOrDie(key string) []int {
	value, st := c.GetIntSlice(key)
	if !st.Ok() {
		panic(st)
	}
	return value
}

// GetFloatSliceOrDie returns the float64 slice associated with key.
// It panics with the returned status if the value cannot be read.
func (c *ConfigView) GetFloatSliceOrDie(key string) []float64 {
	value, st := c.GetFloatSlice(key)
	if !st.Ok() {
		panic(st)
	}
	return value
}

// GetStringSliceOrDie returns the string slice associated with key.
// It panics with the returned status if the value cannot be read.
func (c *ConfigView) GetStringSliceOrDie(key string) []string {
	value, st := c.GetStringSlice(key)
	if !st.Ok() {
		panic(st)
	}
	return value
}

// GetMapOrDie returns the map associated with key.
// It panics with the returned status if the value cannot be read.
func (c *ConfigView) GetMapOrDie(key string) map[string]any {
	value, st := c.GetMap(key)
	if !st.Ok() {
		panic(st)
	}
	return value
}

///////////////////////////////////////////////////////////////////
// getters or default

// GetRawOrDefault returns the value associated with key, or defaultValue
// when the read returns any non-OK status.
func (c *ConfigView) GetRawOrDefault(key string, defaultValue any) any {
	value, st := c.GetRaw(key)
	if !st.Ok() {
		return defaultValue
	}
	return value
}

// GetBoolOrDefault returns the bool value associated with key, or
// defaultValue when the read returns any non-OK status.
func (c *ConfigView) GetBoolOrDefault(key string, defaultValue bool) bool {
	value, st := c.GetBool(key)
	if !st.Ok() {
		return defaultValue
	}
	return value
}

// GetIntOrDefault returns the int value associated with key, or
// defaultValue when the read returns any non-OK status.
func (c *ConfigView) GetIntOrDefault(key string, defaultValue int) int {
	value, st := c.GetInt(key)
	if !st.Ok() {
		return defaultValue
	}
	return value
}

// GetFloatOrDefault returns the float64 value associated with key, or
// defaultValue when the read returns any non-OK status.
func (c *ConfigView) GetFloatOrDefault(key string, defaultValue float64) float64 {
	value, st := c.GetFloat(key)
	if !st.Ok() {
		return defaultValue
	}
	return value
}

// GetStringOrDefault returns the string value associated with key, or
// defaultValue when the read returns any non-OK status.
func (c *ConfigView) GetStringOrDefault(key string, defaultValue string) string {
	value, st := c.GetString(key)
	if !st.Ok() {
		return defaultValue
	}
	return value
}

// GetRawSliceOrDefault returns the raw slice associated with key, or
// defaultValue when the read returns any non-OK status.
func (c *ConfigView) GetRawSliceOrDefault(key string, defaultValue []any) []any {
	value, st := c.GetRawSlice(key)
	if !st.Ok() {
		return defaultValue
	}
	return value
}

// GetBoolSliceOrDefault returns the bool slice associated with key, or
// defaultValue when the read returns any non-OK status.
func (c *ConfigView) GetBoolSliceOrDefault(key string, defaultValue []bool) []bool {
	value, st := c.GetBoolSlice(key)
	if !st.Ok() {
		return defaultValue
	}
	return value
}

// GetIntSliceOrDefault returns the int slice associated with key, or
// defaultValue when the read returns any non-OK status.
func (c *ConfigView) GetIntSliceOrDefault(key string, defaultValue []int) []int {
	value, st := c.GetIntSlice(key)
	if !st.Ok() {
		return defaultValue
	}
	return value
}

// GetFloatSliceOrDefault returns the float64 slice associated with key, or
// defaultValue when the read returns any non-OK status.
func (c *ConfigView) GetFloatSliceOrDefault(key string, defaultValue []float64) []float64 {
	value, st := c.GetFloatSlice(key)
	if !st.Ok() {
		return defaultValue
	}
	return value
}

// GetStringSliceOrDefault returns the string slice associated with key, or
// defaultValue when the read returns any non-OK status.
func (c *ConfigView) GetStringSliceOrDefault(key string, defaultValue []string) []string {
	value, st := c.GetStringSlice(key)
	if !st.Ok() {
		return defaultValue
	}
	return value
}

// GetMapOrDefault returns the map associated with key, or defaultValue
// when the read returns any non-OK status.
func (c *ConfigView) GetMapOrDefault(key string, defaultValue map[string]any) map[string]any {
	value, st := c.GetMap(key)
	if !st.Ok() {
		return defaultValue
	}
	return value
}
