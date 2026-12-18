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
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func newTestConfig(t *testing.T) Config {
	t.Helper()

	c := NewViperConfig("test")
	if c == nil {
		t.Fatal("NewViperConfig returned nil")
	}
	return c
}

func assertError(t *testing.T, st interface{ Ok() bool }) {
	t.Helper()
	if st.Ok() {
		t.Fatalf("expected non-OK status")
	}
}

func fixturePath(name string) string {
	return filepath.Join("testdata", name)
}

func assertConfigValues(t *testing.T, c Config) {
	t.Helper()

	tests := []struct {
		key   string
		check func() bool
	}{
		{"app.name", func() bool {
			v, st := c.GetString("app.name")
			return st.Ok() && v == "kumo"
		}},
		{"app.debug", func() bool {
			v, st := c.GetBool("app.debug")
			return st.Ok() && v
		}},
		{"app.version", func() bool {
			v, st := c.GetString("app.version")
			return st.Ok() && v == "1.2.3"
		}},
		{"server.host", func() bool {
			v, st := c.GetString("server.host")
			return st.Ok() && v == "127.0.0.1"
		}},
		{"server.port", func() bool {
			v, st := c.GetInt("server.port")
			return st.Ok() && v == 8080
		}},
		{"server.timeout", func() bool {
			v, st := c.GetFloat("server.timeout")
			return st.Ok() && v == 30.5
		}},
		{"server.enabled", func() bool {
			v, st := c.GetBool("server.enabled")
			return st.Ok() && v
		}},
		{"database.driver", func() bool {
			v, st := c.GetString("database.driver")
			return st.Ok() && v == "postgres"
		}},
		{"database.port", func() bool {
			v, st := c.GetInt("database.port")
			return st.Ok() && v == 5432
		}},
		{"database.max_connections", func() bool {
			v, st := c.GetInt("database.max_connections")
			return st.Ok() && v == 100
		}},
	}

	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			if !tt.check() {
				t.Errorf("unexpected value for key %q", tt.key)
			}
		})
	}
}

// -----------------------------------------------------------------------------
// Config creation and name
// -----------------------------------------------------------------------------

func TestNewViperConfig(t *testing.T) {
	c := NewViperConfig("application")
	if c == nil {
		t.Fatal("expected non-nil config")
	}

	if got := c.Name(); got != "application" {
		t.Fatalf("Name() = %q, want %q", got, "application")
	}
}

func TestViperConfigName(t *testing.T) {
	c := newTestConfig(t)

	if got := c.Name(); got != "test" {
		t.Fatalf("Name() = %q, want %q", got, "test")
	}
}

// -----------------------------------------------------------------------------
// Set and Get
// -----------------------------------------------------------------------------

func TestViperConfigSetAndGet(t *testing.T) {
	c := newTestConfig(t)

	c.SetRaw("raw", "value")
	c.SetBool("bool", true)
	c.SetInt("int", 100)
	c.SetFloat("float", 12.5)
	c.SetString("string", "kumo")

	if got, st := c.GetRaw("raw"); !st.Ok() || got != "value" {
		t.Fatalf("GetRaw() = %v, status OK = %v", got, st.Ok())
	}

	if got, st := c.GetBool("bool"); !st.Ok() || !got {
		t.Fatalf("GetBool() = %v, status OK = %v", got, st.Ok())
	}

	if got, st := c.GetInt("int"); !st.Ok() || got != 100 {
		t.Fatalf("GetInt() = %v, status OK = %v", got, st.Ok())
	}

	if got, st := c.GetFloat("float"); !st.Ok() || got != 12.5 {
		t.Fatalf("GetFloat() = %v, status OK = %v", got, st.Ok())
	}

	if got, st := c.GetString("string"); !st.Ok() || got != "kumo" {
		t.Fatalf("GetString() = %v, status OK = %v", got, st.Ok())
	}
}

func TestViperConfigGetMissingKey(t *testing.T) {
	c := newTestConfig(t)

	if got, st := c.GetRaw("missing"); st.Ok() || got != nil {
		t.Fatalf("GetRaw(missing) = %v, status OK = %v", got, st.Ok())
	} else if !st.IsNotFoundError() {
		t.Fatalf("GetRaw(missing) error is not NotFound")
	}

	if got, st := c.GetBool("missing"); st.Ok() || got {
		t.Fatalf("GetBool(missing) = %v, status OK = %v", got, st.Ok())
	} else if !st.IsNotFoundError() {
		t.Fatalf("GetBool(missing) error is not NotFound")
	}

	if got, st := c.GetInt("missing"); st.Ok() || got != 0 {
		t.Fatalf("GetInt(missing) = %v, status OK = %v", got, st.Ok())
	} else if !st.IsNotFoundError() {
		t.Fatalf("GetInt(missing) error is not NotFound")
	}

	if got, st := c.GetFloat("missing"); st.Ok() || got != 0 {
		t.Fatalf("GetFloat(missing) = %v, status OK = %v", got, st.Ok())
	} else if !st.IsNotFoundError() {
		t.Fatalf("GetFloat(missing) error is not NotFound")
	}

	if got, st := c.GetString("missing"); st.Ok() || got != "" {
		t.Fatalf("GetString(missing) = %v, status OK = %v", got, st.Ok())
	} else if !st.IsNotFoundError() {
		t.Fatalf("GetString(missing) error is not NotFound")
	}
}

func TestViperConfigGetInvalidConversion(t *testing.T) {
	c := newTestConfig(t)

	c.SetString("invalid.bool", "not-a-bool")
	c.SetString("invalid.int", "not-an-int")
	c.SetString("invalid.float", "not-a-float")

	tests := []struct {
		name string
		read func() bool
	}{
		{
			name: "bool",
			read: func() bool {
				_, st := c.GetBool("invalid.bool")
				return !st.Ok()
			},
		},
		{
			name: "int",
			read: func() bool {
				_, st := c.GetInt("invalid.int")
				return !st.Ok()
			},
		},
		{
			name: "float",
			read: func() bool {
				_, st := c.GetFloat("invalid.float")
				return !st.Ok()
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !tt.read() {
				t.Errorf("expected conversion error for %s", tt.name)
			}
		})
	}
}

// -----------------------------------------------------------------------------
// Exists
// -----------------------------------------------------------------------------

func TestViperConfigExists(t *testing.T) {
	c := newTestConfig(t)

	c.SetString("app.name", "kumo")
	c.SetInt("server.port", 8080)

	tests := []struct {
		key  string
		want bool
	}{
		{"app.name", true},
		{"server.port", true},
		{"app", true},
		{"missing", false},
		{"missing.key", false},
	}

	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			if got := c.Exists(tt.key); got != tt.want {
				t.Errorf("Exists(%q) = %v, want %v", tt.key, got, tt.want)
			}
		})
	}
}

// -----------------------------------------------------------------------------
// ContainPrefix
// -----------------------------------------------------------------------------

func TestViperConfigContainPrefix(t *testing.T) {
	c := newTestConfig(t)

	c.SetString("app.name", "kumo")
	c.SetBool("app.debug", true)
	c.SetInt("server.port", 8080)
	c.SetString("application.name", "other")

	tests := []struct {
		prefix string
		want   bool
	}{
		{"app", true},
		{"app.", true},
		{"app.name", true},
		{"app.missing", false},
		{"application", true},
		{"ap", false},
		{"server", true},
		{"server.port", true},
		{"database", false},
		{"", true},
	}

	for _, tt := range tests {
		t.Run(tt.prefix, func(t *testing.T) {
			if got := c.ContainPrefix(tt.prefix); got != tt.want {
				t.Errorf("ContainPrefix(%q) = %v, want %v",
					tt.prefix, got, tt.want)
			}
		})
	}
}

func TestViperConfigContainPrefixEmptyConfig(t *testing.T) {
	c := newTestConfig(t)

	if c.ContainPrefix("") {
		t.Fatal("empty config should not contain an empty prefix")
	}

	if c.ContainPrefix("app") {
		t.Fatal("empty config should not contain app prefix")
	}
}

// -----------------------------------------------------------------------------
// Sub
// -----------------------------------------------------------------------------

func TestViperConfigSub(t *testing.T) {
	c := newTestConfig(t)

	c.SetString("app.name", "kumo")
	c.SetBool("app.debug", true)
	c.SetInt("server.port", 8080)

	sub := c.Sub("app")
	if sub == nil {
		t.Fatal("Sub(app) returned nil")
	}

	if got := sub.Name(); got != "test.app" {
		t.Errorf("Sub.Name() = %q, want %q", got, "test.app")
	}

	if got, st := sub.GetString("name"); !st.Ok() || got != "kumo" {
		t.Errorf("Sub.GetString(name) = %q, status OK = %v", got, st.Ok())
	}

	if got, st := sub.GetBool("debug"); !st.Ok() || !got {
		t.Errorf("Sub.GetBool(debug) = %v, status OK = %v", got, st.Ok())
	}

	if sub.Exists("server.port") {
		t.Error("app subtree should not contain server.port")
	}
}

func TestViperConfigSubMissing(t *testing.T) {
	c := newTestConfig(t)

	if sub := c.Sub("missing"); sub != nil {
		t.Fatal("Sub(missing) should return nil")
	}
}

func TestViperConfigViewSub(t *testing.T) {
	c := newTestConfig(t)
	c.SetString("app.name", "kumo")

	sub := c.View().Sub("app")
	if sub == nil {
		t.Fatal("View.Sub(app) returned nil")
	}

	if got := sub.Name(); got != "test.app" {
		t.Errorf("Sub.Name() = %q, want %q", got, "test.app")
	}

	if got, st := sub.GetString("name"); !st.Ok() || got != "kumo" {
		t.Errorf("Sub.GetString(name) = %q, status OK = %v", got, st.Ok())
	}
}

// -----------------------------------------------------------------------------
// View
// -----------------------------------------------------------------------------

func TestViperConfigView(t *testing.T) {
	c := newTestConfig(t)
	c.SetString("app.name", "kumo")

	view := c.View()
	if view == nil {
		t.Fatal("View() returned nil")
	}

	if got := view.Name(); got != "test" {
		t.Errorf("View.Name() = %q, want %q", got, "test")
	}

	if got, st := view.GetString("app.name"); !st.Ok() || got != "kumo" {
		t.Errorf("View.GetString(app.name) = %q, status OK = %v", got, st.Ok())
	}

	c.SetString("app.name", "updated")

	if got, st := view.GetString("app.name"); !st.Ok() || got != "updated" {
		t.Errorf("View should observe updates; got %q, status OK = %v", got, st.Ok())
	}
}

func TestViperConfigViewReadMethods(t *testing.T) {
	c := newTestConfig(t)

	c.SetRaw("raw", "value")
	c.SetBool("bool", true)
	c.SetInt("int", 10)
	c.SetFloat("float", 1.5)
	c.SetString("string", "kumo")

	view := c.View()

	if got, st := view.GetRaw("raw"); !st.Ok() || got != "value" {
		t.Errorf("GetRaw() = %v, status OK = %v", got, st.Ok())
	}

	if got, st := view.GetBool("bool"); !st.Ok() || !got {
		t.Errorf("GetBool() = %v, status OK = %v", got, st.Ok())
	}

	if got, st := view.GetInt("int"); !st.Ok() || got != 10 {
		t.Errorf("GetInt() = %v, status OK = %v", got, st.Ok())
	}

	if got, st := view.GetFloat("float"); !st.Ok() || got != 1.5 {
		t.Errorf("GetFloat() = %v, status OK = %v", got, st.Ok())
	}

	if got, st := view.GetString("string"); !st.Ok() || got != "kumo" {
		t.Errorf("GetString() = %v, status OK = %v", got, st.Ok())
	}

	if !view.Exists("raw") {
		t.Error("View.Exists(raw) = false, want true")
	}

	if view.Exists("missing") {
		t.Error("View.Exists(missing) = true, want false")
	}

	if !view.ContainPrefix("raw") {
		t.Error("View.ContainPrefix(raw) = false, want true")
	}

	if view.ContainPrefix("missing") {
		t.Error("View.ContainPrefix(missing) = true, want false")
	}
}

func TestViperConfigViewMissingKey(t *testing.T) {
	view := newTestConfig(t).View()

	if _, st := view.GetRaw("missing"); st.Ok() || !st.IsNotFoundError() {
		t.Error("View.GetRaw(missing) should return NotFound")
	}

	if _, st := view.GetBool("missing"); st.Ok() || !st.IsNotFoundError() {
		t.Error("View.GetBool(missing) should return NotFound")
	}

	if _, st := view.GetInt("missing"); st.Ok() || !st.IsNotFoundError() {
		t.Error("View.GetInt(missing) should return NotFound")
	}

	if _, st := view.GetFloat("missing"); st.Ok() || !st.IsNotFoundError() {
		t.Error("View.GetFloat(missing) should return NotFound")
	}

	if _, st := view.GetString("missing"); st.Ok() || !st.IsNotFoundError() {
		t.Error("View.GetString(missing) should return NotFound")
	}
}

// -----------------------------------------------------------------------------
// Clone
// -----------------------------------------------------------------------------

func TestViperConfigClone(t *testing.T) {
	c := newTestConfig(t)

	c.SetString("app.name", "kumo")
	c.SetBool("app.debug", true)
	c.SetInt("server.port", 8080)

	clone := c.Clone()
	if clone == nil {
		t.Fatal("Clone() returned nil")
	}

	if clone.Name() != c.Name() {
		t.Errorf("Clone.Name() = %q, want %q", clone.Name(), c.Name())
	}

	assertConfigValue := func(key string, check func(Config) bool) {
		t.Helper()
		if !check(clone) {
			t.Errorf("clone value mismatch for %q", key)
		}
	}

	assertConfigValue("app.name", func(c Config) bool {
		v, st := c.GetString("app.name")
		return st.Ok() && v == "kumo"
	})

	assertConfigValue("app.debug", func(c Config) bool {
		v, st := c.GetBool("app.debug")
		return st.Ok() && v
	})

	assertConfigValue("server.port", func(c Config) bool {
		v, st := c.GetInt("server.port")
		return st.Ok() && v == 8080
	})

	clone.SetString("app.name", "clone")
	if got, _ := c.GetString("app.name"); got != "kumo" {
		t.Errorf("original changed after clone update: %q", got)
	}

	c.SetString("app.name", "original")
	if got, _ := clone.GetString("app.name"); got != "clone" {
		t.Errorf("clone changed after original update: %q", got)
	}
}

func TestViperConfigViewClone(t *testing.T) {
	c := newTestConfig(t)
	c.SetString("app.name", "kumo")

	clone := c.View().Clone()
	if clone == nil {
		t.Fatal("View.Clone() returned nil")
	}

	if got, st := clone.GetString("app.name"); !st.Ok() || got != "kumo" {
		t.Fatalf("clone value = %q, status OK = %v", got, st.Ok())
	}

	clone.SetString("app.name", "clone")

	if got, _ := c.GetString("app.name"); got != "kumo" {
		t.Errorf("View.Clone() should be independent, original = %q", got)
	}
}

// -----------------------------------------------------------------------------
// LoadFile
// -----------------------------------------------------------------------------

func TestViperConfigLoadFile(t *testing.T) {
	formats := []struct {
		name string
		file string
	}{
		{"json", "config.json"},
		{"yaml", "config.yaml"},
		{"toml", "config.toml"},
		{"ini", "config.ini"},
		{"ini_dot", "config_dot.ini"},
	}

	for _, tt := range formats {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestConfig(t)

			st := c.LoadFile(fixturePath(tt.file))
			if !st.Ok() {
				t.Fatalf("LoadFile(%s) failed: %v", tt.file, st)
			}

			assertConfigValues(t, c)
		})
	}
}

func TestViperConfigLoadFileMissing(t *testing.T) {
	c := newTestConfig(t)

	st := c.LoadFile(filepath.Join(t.TempDir(), "missing.yaml"))
	assertError(t, st)
}

func TestViperConfigLoadFileInvalid(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "invalid.yaml")

	if err := os.WriteFile(path, []byte("app: [invalid"), 0600); err != nil {
		t.Fatal(err)
	}

	c := newTestConfig(t)
	assertError(t, c.LoadFile(path))
}

// -----------------------------------------------------------------------------
// LoadString
// -----------------------------------------------------------------------------

func TestViperConfigLoadString(t *testing.T) {
	tests := []struct {
		name    string
		content string
		key     string
		want    string
	}{
		{
			name: "json",
			content: `{
				"app": {
					"name": "kumo"
				}
			}`,
			key:  "app.name",
			want: "kumo",
		},
		{
			name: "yaml",
			content: `
app:
  name: kumo
`,
			key:  "app.name",
			want: "kumo",
		},
		{
			name: "toml",
			content: `
[app]
name = "kumo"
`,
			key:  "app.name",
			want: "kumo",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestConfig(t)

			if st := c.LoadString(tt.content); !st.Ok() {
				t.Fatalf("LoadString failed: %v", st)
			}

			got, st := c.GetString(tt.key)
			if !st.Ok() {
				t.Fatalf("GetString failed: %v", st)
			}

			if got != tt.want {
				t.Errorf("GetString(%q) = %q, want %q", tt.key, got, tt.want)
			}
		})
	}
}

func TestViperConfigLoadStringEmpty(t *testing.T) {
	c := newTestConfig(t)
	assertError(t, c.LoadString(""))
}

func TestViperConfigLoadStringInvalid(t *testing.T) {
	c := newTestConfig(t)
	assertError(t, c.LoadString(`{"app": `))
}

// -----------------------------------------------------------------------------
// Dump
// -----------------------------------------------------------------------------

func TestViperConfigDump(t *testing.T) {
	tests := []struct {
		name string
		ext  string
	}{
		{"json", ".json"},
		{"yaml", ".yaml"},
		{"toml", ".toml"},
		{"unknown_extension_defaults_to_yaml", ".conf"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestConfig(t)
			c.SetString("app.name", "kumo")
			c.SetBool("app.debug", true)
			c.SetInt("server.port", 8080)

			path := filepath.Join(t.TempDir(), "config"+tt.ext)
			if st := c.Dump(path); !st.Ok() {
				t.Fatalf("Dump failed: %v", st)
			}

			if _, err := os.Stat(path); err != nil {
				t.Fatalf("dumped file does not exist: %v", err)
			}

			loaded := newTestConfig(t)
			if st := loaded.LoadFile(path); !st.Ok() {
				t.Fatalf("LoadFile dumped configuration failed: %v", st)
			}

			if got, st := loaded.GetString("app.name"); !st.Ok() || got != "kumo" {
				t.Errorf("app.name = %q, status OK = %v", got, st.Ok())
			}

			if got, st := loaded.GetBool("app.debug"); !st.Ok() || !got {
				t.Errorf("app.debug = %v, status OK = %v", got, st.Ok())
			}

			if got, st := loaded.GetInt("server.port"); !st.Ok() || got != 8080 {
				t.Errorf("server.port = %d, status OK = %v", got, st.Ok())
			}
		})
	}
}

func TestViperConfigDumpInvalidPath(t *testing.T) {
	c := newTestConfig(t)

	path := filepath.Join(t.TempDir(), "missing", "config.yaml")
	assertError(t, c.Dump(path))
}

func TestViperConfigViewDump(t *testing.T) {
	c := newTestConfig(t)
	c.SetString("app.name", "kumo")

	path := filepath.Join(t.TempDir(), "view.yaml")
	if st := c.View().Dump(path); !st.Ok() {
		t.Fatalf("View.Dump failed: %v", st)
	}

	loaded := newTestConfig(t)
	if st := loaded.LoadFile(path); !st.Ok() {
		t.Fatalf("LoadFile failed: %v", st)
	}

	if got, st := loaded.GetString("app.name"); !st.Ok() || got != "kumo" {
		t.Errorf("app.name = %q, status OK = %v", got, st.Ok())
	}
}

// -----------------------------------------------------------------------------
// ToString
// -----------------------------------------------------------------------------

func TestViperConfigToString(t *testing.T) {
	c := newTestConfig(t)

	c.SetString("app.name", "kumo")
	c.SetBool("app.debug", true)
	c.SetInt("server.port", 8080)

	output := c.ToString()
	if output == "" {
		t.Fatal("ToString returned empty string")
	}

	var values map[string]any
	if err := json.Unmarshal([]byte(output), &values); err != nil {
		t.Fatalf("ToString did not return valid JSON: %v", err)
	}

	app, ok := values["app"].(map[string]any)
	if !ok {
		t.Fatal("app section missing")
	}

	if app["name"] != "kumo" {
		t.Errorf("app.name = %v, want kumo", app["name"])
	}

	server, ok := values["server"].(map[string]any)
	if !ok {
		t.Fatal("server section missing")
	}

	if server["port"] != float64(8080) {
		t.Errorf("server.port = %v, want 8080", server["port"])
	}
}

func TestViperConfigViewToString(t *testing.T) {
	c := newTestConfig(t)
	c.SetString("app.name", "kumo")

	output := c.View().ToString()
	if output == "" {
		t.Fatal("View.ToString returned empty string")
	}

	if !strings.Contains(output, `"name": "kumo"`) {
		t.Errorf("unexpected View.ToString output: %s", output)
	}
}

// -----------------------------------------------------------------------------
// Observe
// -----------------------------------------------------------------------------

func TestViperConfigObserveEmptyPath(t *testing.T) {
	c := newTestConfig(t)
	assertError(t, c.Observe(""))
}

func TestViperConfigObserve(t *testing.T) {
	c := newTestConfig(t)

	path := filepath.Join(t.TempDir(), "config.yaml")
	content := []byte("app:\n  name: kumo\n")

	if err := os.WriteFile(path, content, 0600); err != nil {
		t.Fatal(err)
	}

	if st := c.LoadFile(path); !st.Ok() {
		t.Fatalf("LoadFile failed: %v", st)
	}

	if st := c.Observe(path); !st.Ok() {
		t.Fatalf("Observe failed: %v", st)
	}
}

// -----------------------------------------------------------------------------
// Format detection
// -----------------------------------------------------------------------------

func TestDetectConfigType(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{"empty", "", ""},
		{"spaces", "   \n\t ", ""},
		{"json_object", `{"app":"kumo"}`, "json"},
		{"json_array", `[{"app":"kumo"}]`, "json"},
		{"toml_array", `[app]`, "toml"},
		{"yaml", "app:\n  name: kumo", "yaml"},
		{"yaml_leading_spaces", "  app:\n    name: kumo", "yaml"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := detectConfigType(tt.content); got != tt.want {
				t.Errorf("detectConfigType() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDetectConfigTypeFromPath(t *testing.T) {
	tests := []struct {
		path string
		want string
	}{
		{"config.json", "json"},
		{"config.yaml", "yaml"},
		{"config.yml", "yaml"},
		{"config.toml", "toml"},
		{"config.ini", "ini"},
		{"config.env", "env"},
		{"config.JSON", "json"},
		{"config.YAML", "yaml"},
		{"config.unknown", ""},
		{"config", ""},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			if got := detectConfigTypeFromPath(tt.path); got != tt.want {
				t.Errorf("detectConfigTypeFromPath(%q) = %q, want %q",
					tt.path, got, tt.want)
			}
		})
	}
}

// -----------------------------------------------------------------------------
// Interface assertions
// -----------------------------------------------------------------------------

func TestViperConfigInterfaceImplementation(t *testing.T) {
	var c Config = NewViperConfig("config")
	var view ConfigView = c.View()

	if c == nil {
		t.Fatal("Config implementation is nil")
	}

	if view == nil {
		t.Fatal("ConfigView implementation is nil")
	}
}

func TestViperConfigViewIndependentClone(t *testing.T) {
	c := newTestConfig(t)
	c.SetString("app.name", "kumo")

	view := c.View()
	clone := view.Clone()

	if reflect.ValueOf(view).IsNil() {
		t.Fatal("view is nil")
	}

	if clone == nil {
		t.Fatal("clone is nil")
	}

	clone.SetString("app.name", "changed")

	if got, st := view.GetString("app.name"); !st.Ok() || got != "kumo" {
		t.Errorf("view changed after clone update: %q", got)
	}
}
