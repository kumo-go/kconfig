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
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/fsnotify/fsnotify"
	"github.com/kumo-go/kconfig/engine"
	"github.com/kumo-go/status"
)

type engineConfig struct {
	*ConfigHelper

	v    *engine.Engine
	name string

	fileMu         sync.Mutex
	fileCallbacks  []func()
}

// NewEngineConfig creates an Engine-backed configuration.
func NewEngineConfig(name string) Config {
	return newEngineConfig(engine.New(), name)
}

func newEngineConfig(v *engine.Engine, name string) *engineConfig {
	c := &engineConfig{
		v:    v,
		name: name,
	}

	c.ConfigHelper = &ConfigHelper{
		Config: c,
	}

	return c
}

// Name returns the configuration name.
func (c *engineConfig) Name() string {
	return c.name
}

// Clone creates an independent configuration from the current effective values.
func (c *engineConfig) Clone() Config {
	v := engine.New()

	if st := v.MergeConfigMap(cloneConfigMap(c.v.AllSettings())); !st.Ok() {
		panic(st)
	}

	return newEngineConfig(v, c.name)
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

// Dump writes the effective configuration to path.
func (c *engineConfig) Dump(path string) status.Status {
	v := engine.New()

	if st := v.MergeConfigMap(c.v.AllSettings()); !st.Ok() {
		return st
	}

	return dumpEngineConfig(v, path)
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
func (c *engineConfig) Sub(key string) Config {
	sub := c.v.Sub(key)
	if sub == nil {
		return nil
	}

	v := engine.New()
	if st := v.MergeConfigMap(cloneConfigMap(sub.AllSettings())); !st.Ok() {
		panic(st)
	}

	return newEngineConfig(v, c.name+"."+key)
}

// Sub returns an independent configuration subtree.
func (c *viperConfigView) Sub(key string) Config {
	sub := c.v.Sub(key)
	if sub == nil {
		return nil
	}

	v := engine.New()
	if st := v.MergeConfigMap(cloneConfigMap(sub.AllSettings())); !st.Ok() {
		panic(st)
	}

	return newEngineConfig(v, c.name+"."+key)
}

// View returns a read-only view over the same underlying Engine instance.
func (c *engineConfig) View() ConfigView {
	return &viperConfigView{
		v:    c.v,
		name: c.name,
	}
}

// LoadFile loads configuration from a file.
func (c *engineConfig) LoadFile(path string) status.Status {
	configType := detectConfigTypeFromPath(path)
	if configType == "" {
		configType = "yaml"
	}

	c.v.SetConfigFile(path)
	c.v.SetConfigType(configType)

	return c.v.ReadInConfig()
}

// LoadString loads configuration from a string.
func (c *engineConfig) LoadString(content string) status.Status {
	configType := detectConfigType(content)
	if configType == "" {
		return status.InvalidArgumentErrorf("unable to detect configuration format")
	}

	c.v.SetConfigType(configType)

	return c.v.ReadConfig(bytes.NewBufferString(content))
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

// dumpEngineConfig encodes configuration using the selected format and writes it
// to path. Unknown extensions default to YAML.
func dumpEngineConfig(v *engine.Engine, path string) status.Status {
	configType := detectConfigTypeFromPath(path)
	if configType == "" {
		configType = "yaml"
	}

	v.SetConfigType(configType)

	var buf bytes.Buffer
	if st := v.WriteConfigTo(&buf); !st.Ok() {
		return st
	}

	if err := os.WriteFile(path, buf.Bytes(), 0644); err != nil {
		return status.InternalWrap(err.Error(), err)
	}

	return status.OkStatus()
}

// viperConfigView is a read-only view over an Engine instance.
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
	if st := v.MergeConfigMap(cloneConfigMap(c.v.AllSettings())); !st.Ok() {
		panic(st)
	}
	return newEngineConfig(v, c.name)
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
	return c.v.GetBool(key)
}

// GetInt returns the integer value associated with key.
func (c *viperConfigView) GetInt(key string) (int, status.Status) {
	return c.v.GetInt(key)
}

// GetFloat returns the floating-point value associated with key.
func (c *viperConfigView) GetFloat(key string) (float64, status.Status) {
	return c.v.GetFloat64(key)
}

// GetString returns the string value associated with key.
func (c *viperConfigView) GetString(key string) (string, status.Status) {
	return c.v.GetString(key)
}

// Exists reports whether key exists.
func (c *viperConfigView) Exists(key string) bool {
	return c.v.IsSet(key)
}

// Dump writes the effective configuration to path.
func (c *viperConfigView) Dump(path string) status.Status {
	v := engine.New()
	if st := v.MergeConfigMap(cloneConfigMap(c.v.AllSettings())); !st.Ok() {
		return st
	}
	return dumpEngineConfig(v, path)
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
func (c *engineConfig) Observe(path string) status.Status {
	if path == "" {
		return status.InvalidArgumentErrorf("configuration file path is empty")
	}

	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return status.NotFoundWrap(fmt.Sprintf("configuration file %q does not exist", path), err)
		}
		return status.InternalWrap(err.Error(), err)
	}

	c.v.SetConfigFile(path)

	// The engine reloads the file before invoking the change handler;
	// the handler fans out to all registered file-change callbacks.
	c.v.OnConfigChange(func(_ fsnotify.Event) {
		c.runFileCallbacks()
	})

	return c.v.WatchConfig()
}

// Unobserve stops watching the configuration file and releases watcher
// resources.
func (c *engineConfig) Unobserve() status.Status {
	return c.v.UnwatchConfig()
}

// OnFileChange registers a callback invoked after the watched file changed
// and the configuration was reloaded.
func (c *engineConfig) OnFileChange(cb func()) {
	if cb == nil {
		return
	}

	c.fileMu.Lock()
	defer c.fileMu.Unlock()

	c.fileCallbacks = append(c.fileCallbacks, cb)
}

// runFileCallbacks invokes all registered file-change callbacks.
func (c *engineConfig) runFileCallbacks() {
	c.fileMu.Lock()
	callbacks := make([]func(), len(c.fileCallbacks))
	copy(callbacks, c.fileCallbacks)
	c.fileMu.Unlock()

	for _, cb := range callbacks {
		cb()
	}
}
