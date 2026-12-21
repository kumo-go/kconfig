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
	"encoding/json"
	"strings"

	"github.com/kumo-go/kconfig/engine"
	"github.com/kumo-go/kconfig/identity"
	"github.com/kumo-go/status"
)

type engineConfig struct {
	*ConfigHelper

	v          *engine.Engine
	name       string
	configType identity.ConfigType
}

// NewEngineConfig creates an Engine-backed configuration.
func NewEngineConfig(name string) ConfigCore {
	return newEngineConfig(engine.New(), name)
}

func newEngineConfig(v *engine.Engine, name string) *engineConfig {
	c := &engineConfig{
		v:          v,
		name:       name,
		configType: identity.UnknownType,
	}

	c.ConfigHelper = &ConfigHelper{
		ConfigCore: c,
	}

	return c
}

// Name returns the configuration name.
func (c *engineConfig) Name() string {
	return c.name
}

// Type returns the configuration format.
func (c *engineConfig) Type() identity.ConfigType {
	return c.configType
}

// Clone creates an independent configuration.
func (c *engineConfig) Clone() ConfigCore {
	return newEngineConfigWithType(c.v.Clone(), c.name, c.configType)
}

func newEngineConfigWithType(
	v *engine.Engine,
	name string,
	configType identity.ConfigType,
) *engineConfig {
	c := newEngineConfig(v, name)
	c.configType = configType
	return c
}

// GetRaw returns the raw value associated with key.
func (c *engineConfig) GetRaw(key string) (any, status.Status) {
	if !c.v.IsSet(key) {
		return nil, status.NotFoundErrorf("configuration key %q not found", key)
	}

	return cloneConfigValue(c.v.Get(key)), status.OkStatus()
}

// GetBool returns the boolean value associated with key.
func (c *engineConfig) GetBool(key string) (bool, status.Status) {
	return c.v.GetBool(key)
}

// GetInt returns the integer value associated with key.
func (c *engineConfig) GetInt(key string) (int, status.Status) {
	return c.v.GetInt(key)
}

// GetFloat returns the floating-point value associated with key.
func (c *engineConfig) GetFloat(key string) (float64, status.Status) {
	return c.v.GetFloat64(key)
}

// GetString returns the string value associated with key.
func (c *engineConfig) GetString(key string) (string, status.Status) {
	return c.v.GetString(key)
}

// Exists reports whether key exists.
func (c *engineConfig) Exists(key string) bool {
	return c.v.IsSet(key)
}

// Dump serializes the configuration using the specified format.
func (c *engineConfig) Dump(configType identity.ConfigType) (string, status.Status) {
	if configType == identity.AutoDetectType || configType == identity.UnknownType {
		return "", status.InvalidArgumentErrorf(
			"invalid configuration format for dump: %v",
			configType,
		)
	}

	return c.v.Serialize(configType)
}

// ToString returns the effective configuration as indented JSON.
func (c *engineConfig) ToString() string {
	data, err := json.MarshalIndent(c.v.AllSettings(), "", "  ")
	if err != nil {
		return ""
	}

	return string(data)
}

// ContainPrefix reports whether any configuration key has the given prefix.
func (c *engineConfig) ContainPrefix(prefix string) bool {
	return containPrefix(c.v, prefix)
}

// Sub returns an independent configuration subtree.
func (c *engineConfig) Sub(key string) ConfigCore {
	sub := c.v.Sub(key)
	if sub == nil {
		return nil
	}

	v := engine.New()
	if st := v.MergeConfigMap(cloneConfigMap(sub.AllSettings())); !st.Ok() {
		panic(st)
	}

	return newEngineConfigWithType(v, c.name+"."+key, c.configType)
}

// View returns a read-only view over the same underlying Engine instance.
func (c *engineConfig) View() ConfigViewCore {
	return &engineConfigView{
		v:          c.v,
		name:       c.name,
		configType: c.configType,
	}
}

// LoadString loads configuration from a string using the specified format.
func (c *engineConfig) LoadString(
	content string,
	configType identity.ConfigType,
) status.Status {
	if configType != identity.AutoDetectType {
		if configType == identity.UnknownType {
			return status.InvalidArgumentErrorf(
				"invalid configuration format: %v",
				configType,
			)
		}

		if st := c.v.ReadConfigString(content, configType); !st.Ok() {
			return st
		}

		c.configType = configType
		return status.OkStatus()
	}

	if strings.TrimSpace(content) == "" {
		return status.InvalidArgumentErrorf(
			"unable to detect configuration format from empty content",
		)
	}

	decoderTypes := c.v.DecoderTypes()
	if len(decoderTypes) == 0 {
		return status.NotFoundErrorf(
			"no configuration decoders registered",
		)
	}

	var lastStatus status.Status

	for _, candidate := range decoderTypes {
		if candidate == identity.AutoDetectType ||
			candidate == identity.UnknownType {
			continue
		}

		if st := c.v.ReadConfigString(content, candidate); st.Ok() {
			c.configType = candidate
			return status.OkStatus()
		} else {
			lastStatus = st
		}
	}

	return status.InvalidArgumentErrorf(
		"unable to detect configuration format: %v",
		lastStatus,
	)
}

// SetRaw sets the value associated with key.
func (c *engineConfig) SetRaw(key string, value any) {
	c.v.Set(key, value)
}

// SetBool sets a boolean value.
func (c *engineConfig) SetBool(key string, value bool) {
	c.v.Set(key, value)
}

// SetInt sets an integer value.
func (c *engineConfig) SetInt(key string, value int) {
	c.v.Set(key, value)
}

// SetFloat sets a floating-point value.
func (c *engineConfig) SetFloat(key string, value float64) {
	c.v.Set(key, value)
}

// SetString sets a string value.
func (c *engineConfig) SetString(key string, value string) {
	c.v.Set(key, value)
}

// engineConfigView is a read-only view over an Engine instance.
type engineConfigView struct {
	v          *engine.Engine
	name       string
	configType identity.ConfigType
}

// Name returns the configuration name.
func (c *engineConfigView) Name() string {
	return c.name
}

// Type returns the configuration format.
func (c *engineConfigView) Type() identity.ConfigType {
	return c.configType
}

// Clone creates an independent mutable configuration.
func (c *engineConfigView) Clone() ConfigCore {
	return newEngineConfigWithType(c.v.Clone(), c.name, c.configType)
}

// GetRaw returns the raw value associated with key.
func (c *engineConfigView) GetRaw(key string) (any, status.Status) {
	if !c.v.IsSet(key) {
		return nil, status.NotFoundErrorf("configuration key %q not found", key)
	}

	return cloneConfigValue(c.v.Get(key)), status.OkStatus()
}

// GetBool returns the boolean value associated with key.
func (c *engineConfigView) GetBool(key string) (bool, status.Status) {
	return c.v.GetBool(key)
}

// GetInt returns the integer value associated with key.
func (c *engineConfigView) GetInt(key string) (int, status.Status) {
	return c.v.GetInt(key)
}

// GetFloat returns the floating-point value associated with key.
func (c *engineConfigView) GetFloat(key string) (float64, status.Status) {
	return c.v.GetFloat64(key)
}

// GetString returns the string value associated with key.
func (c *engineConfigView) GetString(key string) (string, status.Status) {
	return c.v.GetString(key)
}

// Exists reports whether key exists.
func (c *engineConfigView) Exists(key string) bool {
	return c.v.IsSet(key)
}

// Dump serializes the configuration using the specified format.
func (c *engineConfigView) Dump(configType identity.ConfigType) (string, status.Status) {
	if configType == identity.AutoDetectType || configType == identity.UnknownType {
		return "", status.InvalidArgumentErrorf(
			"invalid configuration format for dump: %v",
			configType,
		)
	}

	return c.v.Serialize(configType)
}

// ToString returns the effective configuration as indented JSON.
func (c *engineConfigView) ToString() string {
	data, err := json.MarshalIndent(c.v.AllSettings(), "", "  ")
	if err != nil {
		return ""
	}

	return string(data)
}

// ContainPrefix reports whether any configuration key has the given prefix.
func (c *engineConfigView) ContainPrefix(prefix string) bool {
	return containPrefix(c.v, prefix)
}

// Sub returns an independent configuration subtree.
func (c *engineConfigView) Sub(key string) ConfigCore {
	sub := c.v.Sub(key)
	if sub == nil {
		return nil
	}

	v := engine.New()
	if st := v.MergeConfigMap(cloneConfigMap(sub.AllSettings())); !st.Ok() {
		panic(st)
	}

	return newEngineConfigWithType(v, c.name+"."+key, c.configType)
}

// containPrefix reports whether any configuration key has the given prefix.
func containPrefix(v *engine.Engine, prefix string) bool {
	prefix = strings.TrimSuffix(prefix, ".")
	if prefix == "" {
		return len(v.AllKeys()) > 0
	}

	for _, key := range v.AllKeys() {
		if key == prefix || strings.HasPrefix(key, prefix+".") {
			return true
		}
	}

	return false
}

// BindEnv binds a configuration key to one or more environment variables.
func (c *engineConfig) BindEnv(key string, envNames ...string) status.Status {
	return c.v.BindEnv(append([]string{key}, envNames...)...)
}

// SetEnvPrefix sets the prefix used when looking up environment variables.
func (c *engineConfig) SetEnvPrefix(prefix string) {
	c.v.SetEnvPrefix(prefix)
}

// AutomaticEnv enables automatic environment variable lookup.
func (c *engineConfig) AutomaticEnv() {
	c.v.AutomaticEnv()
}

// SetEnvKeyReplacer sets the replacer used to transform configuration keys
// into environment variable names.
func (c *engineConfig) SetEnvKeyReplacer(replacer *strings.Replacer) {
	c.v.SetEnvKeyReplacer(replacer)
}

// AllowEmptyEnv controls whether empty environment variables are considered set.
func (c *engineConfig) AllowEmptyEnv(allow bool) {
	c.v.AllowEmptyEnv(allow)
}

func (c *engineConfig) settingsMap(resolveEnv bool) (map[string]any, status.Status) {
	if c == nil || c.v == nil {
		return nil, status.FailedPreconditionErrorf(
			"configuration is not initialized",
		)
	}

	var settings map[string]any
	if resolveEnv {
		settings = c.v.AllSettings()
	} else {
		settings = c.v.AllSettingsWithoutEnv()
	}

	return cloneConfigMap(settings), status.OkStatus()
}

// AllSettings returns all configuration settings, resolving environment
// variable overrides.
func (c *engineConfig) AllSettings() (map[string]any, status.Status) {
	if c == nil || c.v == nil {
		return nil, status.FailedPreconditionErrorf(
			"configuration is not initialized",
		)
	}

	return cloneConfigMap(c.v.AllSettings()), status.OkStatus()
}

// Resolve returns the resolved value associated with key.
func (c *engineConfig) Resolve(key string) (any, status.Status) {
	value, st := c.GetRaw(key)
	if !st.Ok() {
		return nil, st
	}

	return resolveValue(c.View(), key, value)
}

// ResolveAll resolves all settings, including environment variable
// overrides.
func (c *engineConfig) ResolveAll() (any, status.Status) {
	value, st := c.AllSettings()
	if !st.Ok() {
		return nil, st
	}

	return resolveValue(c.View(), "", value)
}

// ResolveAllWithoutEnv resolves all settings without applying
// environment variable overrides.
func (c *engineConfig) ResolveAllWithoutEnv() (any, status.Status) {
	value, st := c.AllSettingsWithoutEnv()
	if !st.Ok() {
		return nil, st
	}

	return resolveValue(c.View(), "", value)
}

// AllSettingsWithoutEnv returns all configuration settings without
// resolving environment variable overrides.
func (c *engineConfig) AllSettingsWithoutEnv() (map[string]any, status.Status) {
	if c == nil || c.v == nil {
		return nil, status.FailedPreconditionErrorf(
			"configuration is not initialized",
		)
	}

	return cloneConfigMap(c.v.AllSettingsWithoutEnv()), status.OkStatus()
}

// AllSettings returns all configuration settings, resolving environment
// variable overrides.
func (c *engineConfigView) AllSettings() (map[string]any, status.Status) {
	if c == nil || c.v == nil {
		return nil, status.FailedPreconditionErrorf(
			"configuration is not initialized",
		)
	}

	return cloneConfigMap(c.v.AllSettings()), status.OkStatus()
}

// AllSettingsWithoutEnv returns all configuration settings without
// resolving environment variable overrides.
func (c *engineConfigView) AllSettingsWithoutEnv() (map[string]any, status.Status) {
	if c == nil || c.v == nil {
		return nil, status.FailedPreconditionErrorf(
			"configuration is not initialized",
		)
	}

	return cloneConfigMap(c.v.AllSettingsWithoutEnv()), status.OkStatus()
}

// Resolve returns the resolved value associated with key.
func (c *engineConfigView) Resolve(key string) (any, status.Status) {
	value, st := c.GetRaw(key)
	if !st.Ok() {
		return nil, st
	}

	return resolveValue(c, key, value)
}

// ResolveAll resolves all settings, including environment variable
// overrides.
func (c *engineConfigView) ResolveAll() (any, status.Status) {
	value, st := c.AllSettings()
	if !st.Ok() {
		return nil, st
	}

	return resolveValue(c, "", value)
}

// ResolveAllWithoutEnv resolves all settings without applying
// environment variable overrides.
func (c *engineConfigView) ResolveAllWithoutEnv() (any, status.Status) {
	value, st := c.AllSettingsWithoutEnv()
	if !st.Ok() {
		return nil, st
	}

	return resolveValue(c, "", value)
}
