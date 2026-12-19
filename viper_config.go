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

	"github.com/kumo-go/kconfig/engine"
	"github.com/kumo-go/status"

	"reflect"
)

type viperConfig struct {
	*ConfigHelper

	v    *engine.Engine
	name string
}

// NewViperConfig creates a Engine-backed configuration.
func NewViperConfig(name string) Config {
	return newViperConfig(engine.New(), name)
}

func newViperConfig(v *engine.Engine, name string) *viperConfig {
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
	v := engine.New()

	if err := v.MergeConfigMap(cloneConfigMap(c.v.AllSettings())); err != nil {
		panic(err)
	}

	return newViperConfig(v, c.name)
}

// GetRaw returns the raw value associated with key.
func (c *viperConfig) GetRaw(key string) (any, status.Status) {
	if !c.v.IsSet(key) {
		return nil, status.NotFoundErrorf("configuration key %q not found", key)
	}

	return cloneConfigValue(c.v.Get(key)), status.OkStatus()
}

// GetBool returns the boolean value associated with key.
func (c *viperConfig) GetBool(key string) (bool, status.Status) {
	return c.v.GetBoolE(key)
}

// GetInt returns the integer value associated with key.
func (c *viperConfig) GetInt(key string) (int, status.Status) {
	return c.v.GetIntE(key)
}

// GetFloat returns the floating-point value associated with key.
func (c *viperConfig) GetFloat(key string) (float64, status.Status) {
	return c.v.GetFloat64E(key)
}

// GetString returns the string value associated with key.
func (c *viperConfig) GetString(key string) (string, status.Status) {
	return c.v.GetStringE(key)
}

// Exists reports whether key exists.
func (c *viperConfig) Exists(key string) bool {
	return c.v.IsSet(key)
}

// Dump writes the effective configuration to path.
func (c *viperConfig) Dump(path string) status.Status {
	v := engine.New()

	if err := v.MergeConfigMap(c.v.AllSettings()); err != nil {
		return status.InternalErrorf("merge configuration: %v", err)
	}

	return dumpViperConfig(v, path)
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

// Sub returns an independent configuration subtree.
func (c *viperConfig) Sub(key string) Config {
	sub := c.v.Sub(key)
	if sub == nil {
		return nil
	}

	v := engine.New()
	if err := v.MergeConfigMap(cloneConfigMap(sub.AllSettings())); err != nil {
		panic(err)
	}

	return newViperConfig(v, c.name+"."+key)
}

// Sub returns an independent configuration subtree.
func (c *viperConfigView) Sub(key string) Config {
	sub := c.v.Sub(key)
	if sub == nil {
		return nil
	}

	v := engine.New()
	if err := v.MergeConfigMap(cloneConfigMap(sub.AllSettings())); err != nil {
		panic(err)
	}

	return newViperConfig(v, c.name+"."+key)
}

// View returns a read-only view over the same underlying Engine instance.
func (c *viperConfig) View() ConfigView {
	return &viperConfigView{
		v:    c.v,
		name: c.name,
	}
}

// LoadFile loads configuration from a file.
func (c *viperConfig) LoadFile(path string) status.Status {
	configType := detectConfigTypeFromPath(path)
	if configType == "" {
		configType = "yaml"
	}

	c.v.SetConfigFile(path)
	c.v.SetConfigType(configType)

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

// dumpViperConfig encodes configuration using the selected format and writes it
// to path. Unknown extensions default to YAML.
func dumpViperConfig(v *engine.Engine, path string) status.Status {
	configType := detectConfigTypeFromPath(path)
	if configType == "" {
		configType = "yaml"
	}

	v.SetConfigType(configType)

	var buf bytes.Buffer
	if err := v.WriteConfigTo(&buf); err != nil {
		return status.InternalErrorf("marshal configuration: %v", err)
	}

	if err := os.WriteFile(path, buf.Bytes(), 0644); err != nil {
		return status.InternalErrorf("write configuration file %q: %v", path, err)
	}

	return status.OkStatus()
}

// viperConfigView is a read-only view over a Engine instance.
type viperConfigView struct {
	v    *engine.Engine
	name string
}

// Name returns the configuration name.
func (c *viperConfigView) Name() string {
	return c.name
}

// Clone creates an independent mutable configuration.
func (c *viperConfigView) Clone() Config {
	v := engine.New()
	if err := v.MergeConfigMap(cloneConfigMap(c.v.AllSettings())); err != nil {
		panic(err)
	}
	return newViperConfig(v, c.name)
}

// GetRaw returns the raw value associated with key.
func (c *viperConfigView) GetRaw(key string) (any, status.Status) {
	if !c.v.IsSet(key) {
		return nil, status.NotFoundErrorf("configuration key %q not found", key)
	}

	return cloneConfigValue(c.v.Get(key)), status.OkStatus()
}

// GetBool returns the boolean value associated with key.
func (c *viperConfigView) GetBool(key string) (bool, status.Status) {
	return c.v.GetBoolE(key)
}

// GetInt returns the integer value associated with key.
func (c *viperConfigView) GetInt(key string) (int, status.Status) {
	return c.v.GetIntE(key)
}

// GetFloat returns the floating-point value associated with key.
func (c *viperConfigView) GetFloat(key string) (float64, status.Status) {
	return c.v.GetFloat64E(key)
}

// GetString returns the string value associated with key.
func (c *viperConfigView) GetString(key string) (string, status.Status) {
	return c.v.GetStringE(key)
}

// Exists reports whether key exists.
func (c *viperConfigView) Exists(key string) bool {
	return c.v.IsSet(key)
}

// Dump writes the effective configuration to path.
func (c *viperConfigView) Dump(path string) status.Status {
	v := engine.New()
	if err := v.MergeConfigMap(cloneConfigMap(c.v.AllSettings())); err != nil {
		return status.InternalErrorf("merge configuration: %v", err)
	}
	return dumpViperConfig(v, path)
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

// Observe watches the configuration file for changes.
func (c *viperConfig) Observe(path string) status.Status {
	if _, err := os.Stat(path); err != nil {
		return status.InternalErrorf("observe configuration file: %v", err)
	}

	if path == "" {
		return status.InvalidArgumentErrorf("configuration file path is empty")
	}

	c.v.SetConfigFile(path)
	c.v.WatchConfig()

	return status.OkStatus()
}

func cloneConfigMap(src map[string]any) map[string]any {
	if src == nil {
		return nil
	}

	dst := make(map[string]any, len(src))
	for key, value := range src {
		dst[key] = cloneConfigValue(value)
	}
	return dst
}

func cloneConfigValue(value any) any {
	if value == nil {
		return nil
	}
	return cloneReflectValue(reflect.ValueOf(value)).Interface()
}

func cloneReflectValue(value reflect.Value) reflect.Value {
	switch value.Kind() {
	case reflect.Interface:
		if value.IsNil() {
			return reflect.Zero(value.Type())
		}
		result := reflect.New(value.Type()).Elem()
		result.Set(cloneReflectValue(value.Elem()))
		return result

	case reflect.Map:
		if value.IsNil() {
			return reflect.Zero(value.Type())
		}
		result := reflect.MakeMapWithSize(value.Type(), value.Len())
		iter := value.MapRange()
		for iter.Next() {
			result.SetMapIndex(iter.Key(), cloneReflectValue(iter.Value()))
		}
		return result

	case reflect.Slice:
		if value.IsNil() {
			return reflect.Zero(value.Type())
		}
		result := reflect.MakeSlice(value.Type(), value.Len(), value.Len())
		for i := 0; i < value.Len(); i++ {
			result.Index(i).Set(cloneReflectValue(value.Index(i)))
		}
		return result

	case reflect.Array:
		result := reflect.New(value.Type()).Elem()
		for i := 0; i < value.Len(); i++ {
			result.Index(i).Set(cloneReflectValue(value.Index(i)))
		}
		return result

	default:
		return value
	}
}

var (
	_ Config     = (*viperConfig)(nil)
	_ ConfigView = (*viperConfigView)(nil)
)
