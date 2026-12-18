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
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/kumo-go/kconfig/viper"

	"github.com/kumo-go/status"
)

type viperConfig struct {
	*ConfigHelper

	v    *viper.Viper
	name string
}

// NewViperConfig creates a Viper-backed configuration.
func NewViperConfig(name string) Config {
	return newViperConfig(viper.New(), name)
}

func newViperConfig(v *viper.Viper, name string) *viperConfig {
	c := &viperConfig{
		v:    v,
		name: name,
	}

	c.ConfigHelper = &ConfigHelper{
		Config: c,
	}

	return c
}

// Name returns the configuration name.
func (c *viperConfig) Name() string {
	return c.name
}

// Clone creates an independent configuration from the current effective values.
func (c *viperConfig) Clone() Config {
	v := viper.New()

	if err := v.MergeConfigMap(c.v.AllSettings()); err != nil {
		panic(err)
	}

	return newViperConfig(v, c.name)
}

// GetRaw returns the raw value associated with key.
func (c *viperConfig) GetRaw(key string) (any, status.Status) {
	if !c.v.IsSet(key) {
		return nil, status.NotFoundErrorf("configuration key %q not found", key)
	}

	return c.v.Get(key), status.OkStatus()
}

// GetBool returns the boolean value associated with key.
func (c *viperConfig) GetBool(key string) (bool, status.Status) {
	if !c.v.IsSet(key) {
		return false, status.NotFoundErrorf("configuration key %q not found", key)
	}

	return c.v.GetBool(key), status.OkStatus()
}

// GetInt returns the integer value associated with key.
func (c *viperConfig) GetInt(key string) (int, status.Status) {
	if !c.v.IsSet(key) {
		return 0, status.NotFoundErrorf("configuration key %q not found", key)
	}

	return c.v.GetInt(key), status.OkStatus()
}

// GetFloat returns the floating-point value associated with key.
func (c *viperConfig) GetFloat(key string) (float64, status.Status) {
	if !c.v.IsSet(key) {
		return 0, status.NotFoundErrorf("configuration key %q not found", key)
	}

	return c.v.GetFloat64(key), status.OkStatus()
}

// GetString returns the string value associated with key.
func (c *viperConfig) GetString(key string) (string, status.Status) {
	if !c.v.IsSet(key) {
		return "", status.NotFoundErrorf("configuration key %q not found", key)
	}

	return c.v.GetString(key), status.OkStatus()
}

// Exists reports whether key exists.
func (c *viperConfig) Exists(key string) bool {
	return c.v.IsSet(key)
}

// Dump writes the effective configuration to path.
func (c *viperConfig) Dump(path string) status.Status {
	configType := detectConfigTypeFromPath(path)
	if configType == "" {
		configType = "yaml"
	}

	v := viper.New()
	v.SetConfigType(configType)

	if err := v.MergeConfigMap(c.v.AllSettings()); err != nil {
		return status.InternalErrorf("merge configuration: %v", err)
	}

	if err := v.WriteConfigAs(path); err != nil {
		return status.InternalErrorf("write configuration file %q: %v", path, err)
	}

	return status.OkStatus()
}

// ToString returns the effective configuration as indented JSON.
func (c *viperConfig) ToString() string {
	data, err := json.MarshalIndent(c.v.AllSettings(), "", "  ")
	if err != nil {
		return ""
	}

	return string(data)
}

// ContainPrefix reports whether any configuration key has the given prefix.
func (c *viperConfig) ContainPrefix(prefix string) bool {
	prefix = strings.TrimSuffix(prefix, ".")
	if prefix == "" {
		return len(c.v.AllKeys()) > 0
	}

	for _, key := range c.v.AllKeys() {
		if key == prefix || strings.HasPrefix(key, prefix+".") {
			return true
		}
	}

	return false
}

// Sub returns the configuration subtree associated with key.
func (c *viperConfig) Sub(key string) Config {
	sub := c.v.Sub(key)
	if sub == nil {
		return nil
	}

	return newViperConfig(sub, c.name+"."+key)
}

// View returns a read-only view over the same underlying Viper instance.
func (c *viperConfig) View() ConfigView {
	return &viperConfigView{
		v:    c.v,
		name: c.name,
	}
}

// LoadFile loads configuration from a file.
func (c *viperConfig) LoadFile(path string) status.Status {
	c.v.SetConfigFile(path)

	if err := c.v.ReadInConfig(); err != nil {
		return status.InternalErrorf("load configuration file %q: %v", path, err)
	}

	return status.OkStatus()
}

// LoadString loads configuration from a string.
func (c *viperConfig) LoadString(content string) status.Status {
	configType := detectConfigType(content)
	if configType == "" {
		return status.InvalidArgumentErrorf("unable to detect configuration format")
	}

	c.v.SetConfigType(configType)

	if err := c.v.ReadConfig(bytes.NewBufferString(content)); err != nil {
		return status.InvalidArgumentErrorf("load configuration string: %v", err)
	}

	return status.OkStatus()
}

// SetRaw sets the value associated with key.
func (c *viperConfig) SetRaw(key string, value any) {
	c.v.Set(key, value)
}

// SetBool sets a boolean value.
func (c *viperConfig) SetBool(key string, value bool) {
	c.v.Set(key, value)
}

// SetInt sets an integer value.
func (c *viperConfig) SetInt(key string, value int) {
	c.v.Set(key, value)
}

// SetFloat sets a floating-point value.
func (c *viperConfig) SetFloat(key string, value float64) {
	c.v.Set(key, value)
}

// SetString sets a string value.
func (c *viperConfig) SetString(key string, value string) {
	c.v.Set(key, value)
}

// detectConfigType detects the configuration format from its content.
func detectConfigType(content string) string {
	content = strings.TrimSpace(content)
	if content == "" {
		return ""
	}

	switch {
	case strings.HasPrefix(content, "{"),
		strings.HasPrefix(content, "[{"):
		return "json"

	case strings.HasPrefix(content, "["):
		return "toml"

	default:
		return "yaml"
	}
}

// detectConfigTypeFromPath detects the configuration format from its file extension.
func detectConfigTypeFromPath(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".json":
		return "json"
	case ".toml":
		return "toml"
	case ".yaml", ".yml":
		return "yaml"
	case ".ini":
		return "ini"
	case ".env":
		return "env"
	default:
		return ""
	}
}

// viperConfigView is a read-only view over a Viper instance.
type viperConfigView struct {
	v    *viper.Viper
	name string
}

// Name returns the configuration name.
func (c *viperConfigView) Name() string {
	return c.name
}

// Clone creates an independent mutable configuration.
func (c *viperConfigView) Clone() Config {
	v := viper.New()

	if err := v.MergeConfigMap(c.v.AllSettings()); err != nil {
		panic(err)
	}

	return newViperConfig(v, c.name)
}

// GetRaw returns the raw value associated with key.
func (c *viperConfigView) GetRaw(key string) (any, status.Status) {
	if !c.v.IsSet(key) {
		return nil, status.NotFoundErrorf("configuration key %q not found", key)
	}

	return c.v.Get(key), status.OkStatus()
}

// GetBool returns the boolean value associated with key.
func (c *viperConfigView) GetBool(key string) (bool, status.Status) {
	if !c.v.IsSet(key) {
		return false, status.NotFoundErrorf("configuration key %q not found", key)
	}

	return c.v.GetBool(key), status.OkStatus()
}

// GetInt returns the integer value associated with key.
func (c *viperConfigView) GetInt(key string) (int, status.Status) {
	if !c.v.IsSet(key) {
		return 0, status.NotFoundErrorf("configuration key %q not found", key)
	}

	return c.v.GetInt(key), status.OkStatus()
}

// GetFloat returns the floating-point value associated with key.
func (c *viperConfigView) GetFloat(key string) (float64, status.Status) {
	if !c.v.IsSet(key) {
		return 0, status.NotFoundErrorf("configuration key %q not found", key)
	}

	return c.v.GetFloat64(key), status.OkStatus()
}

// GetString returns the string value associated with key.
func (c *viperConfigView) GetString(key string) (string, status.Status) {
	if !c.v.IsSet(key) {
		return "", status.NotFoundErrorf("configuration key %q not found", key)
	}

	return c.v.GetString(key), status.OkStatus()
}

// Exists reports whether key exists.
func (c *viperConfigView) Exists(key string) bool {
	return c.v.IsSet(key)
}

// Dump writes the effective configuration to path.
func (c *viperConfigView) Dump(path string) status.Status {
	configType := detectConfigTypeFromPath(path)
	if configType == "" {
		configType = "yaml"
	}

	v := viper.New()
	v.SetConfigType(configType)

	if err := v.MergeConfigMap(c.v.AllSettings()); err != nil {
		return status.InternalErrorf("merge configuration: %v", err)
	}

	if err := v.WriteConfigAs(path); err != nil {
		return status.InternalErrorf("write configuration file %q: %v", path, err)
	}

	return status.OkStatus()
}

// ToString returns the effective configuration as indented JSON.
func (c *viperConfigView) ToString() string {
	data, err := json.MarshalIndent(c.v.AllSettings(), "", "  ")
	if err != nil {
		return ""
	}

	return string(data)
}

// ContainPrefix reports whether any configuration key has the given prefix.
func (c *viperConfigView) ContainPrefix(prefix string) bool {
	prefix = strings.TrimSuffix(prefix, ".")
	if prefix == "" {
		return len(c.v.AllKeys()) > 0
	}

	for _, key := range c.v.AllKeys() {
		if key == prefix || strings.HasPrefix(key, prefix+".") {
			return true
		}
	}

	return false
}

// Sub returns the configuration subtree associated with key.
func (c *viperConfigView) Sub(key string) Config {
	sub := c.v.Sub(key)
	if sub == nil {
		return nil
	}

	return newViperConfig(sub, c.name+"."+key)
}

// Observe watches the configuration file for changes.
func (c *viperConfig) Observe(path string) status.Status {
	if path == "" {
		return status.InvalidArgumentErrorf("configuration file path is empty")
	}

	c.v.SetConfigFile(path)
	c.v.WatchConfig()

	return status.OkStatus()
}

var (
	_ Config     = (*viperConfig)(nil)
	_ ConfigView = (*viperConfigView)(nil)
)

// Keep the compiler from reporting an unused import if filesystem checks
// are added to LoadFile in the future.
var _ = os.ErrNotExist
