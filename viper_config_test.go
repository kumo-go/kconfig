package kconfig

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"reflect"
	"strings"

	"github.com/kumo-go/kconfig/engine"
)

func TestNewViperConfig(t *testing.T) {
	cfg := NewViperConfig("test")

	if cfg == nil {
		t.Fatal("NewViperConfig returned nil")
	}
	if cfg.Name() != "test" {
		t.Fatalf("Name() = %q, want %q", cfg.Name(), "test")
	}
}

func TestViperConfigSetAndGet(t *testing.T) {
	cfg := NewViperConfig("test")

	cfg.SetRaw("raw", "value")
	cfg.SetBool("enabled", true)
	cfg.SetInt("count", 42)
	cfg.SetFloat("ratio", 1.5)
	cfg.SetString("name", "kumo")

	tests := []struct {
		name string
		key  string
		want any
		get  func(string) (any, bool)
	}{
		{
			name: "raw",
			key:  "raw",
			want: "value",
			get: func(key string) (any, bool) {
				v, err := cfg.GetRaw(key)
				return v, err.Ok()
			},
		},
		{
			name: "bool",
			key:  "enabled",
			want: true,
			get: func(key string) (any, bool) {
				v, err := cfg.GetBool(key)
				return v, err.Ok()
			},
		},
		{
			name: "int",
			key:  "count",
			want: 42,
			get: func(key string) (any, bool) {
				v, err := cfg.GetInt(key)
				return v, err.Ok()
			},
		},
		{
			name: "float",
			key:  "ratio",
			want: 1.5,
			get: func(key string) (any, bool) {
				v, err := cfg.GetFloat(key)
				return v, err.Ok()
			},
		},
		{
			name: "string",
			key:  "name",
			want: "kumo",
			get: func(key string) (any, bool) {
				v, err := cfg.GetString(key)
				return v, err.Ok()
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := tt.get(tt.key)
			if !ok {
				t.Fatalf("Get(%q) returned error", tt.key)
			}
			if got != tt.want {
				t.Fatalf("Get(%q) = %#v, want %#v", tt.key, got, tt.want)
			}
		})
	}
}

func TestViperConfigGetRawNotFound(t *testing.T) {
	cfg := NewViperConfig("test")

	value, err := cfg.GetRaw("missing")
	if err.Ok() {
		t.Fatal("GetRaw() expected an error for missing key")
	}
	if !err.IsNotFoundError() {
		t.Fatalf("GetRaw() error = %v, want NotFound", err)
	}
	if value != nil {
		t.Fatalf("GetRaw() value = %#v, want nil", value)
	}
}

func TestViperConfigExists(t *testing.T) {
	cfg := NewViperConfig("test")
	cfg.SetString("existing", "value")

	if !cfg.Exists("existing") {
		t.Fatal("Exists() = false, want true")
	}
	if cfg.Exists("missing") {
		t.Fatal("Exists() = true for missing key")
	}
}

func TestViperConfigContainPrefix(t *testing.T) {
	cfg := NewViperConfig("test")
	cfg.SetString("database.host", "localhost")
	cfg.SetInt("database.port", 5432)
	cfg.SetString("server.name", "api")

	tests := []struct {
		prefix string
		want   bool
	}{
		{"database", true},
		{"database.", true},
		{"database.host", true},
		{"database.host.name", false},
		{"data", false},
		{"server", true},
		{"missing", false},
		{"", true},
	}

	for _, tt := range tests {
		t.Run(tt.prefix, func(t *testing.T) {
			if got := cfg.ContainPrefix(tt.prefix); got != tt.want {
				t.Fatalf("ContainPrefix(%q) = %v, want %v",
					tt.prefix, got, tt.want)
			}
		})
	}
}

func TestViperConfigContainPrefixEmpty(t *testing.T) {
	cfg := NewViperConfig("empty")

	if cfg.ContainPrefix("") {
		t.Fatal("ContainPrefix(\"\") = true for empty configuration")
	}
}

func TestViperConfigView(t *testing.T) {
	cfg := NewViperConfig("test")
	cfg.SetString("name", "kumo")

	view := cfg.View()

	if view == nil {
		t.Fatal("View() returned nil")
	}
	if view.Name() != cfg.Name() {
		t.Fatalf("View().Name() = %q, want %q", view.Name(), cfg.Name())
	}

	value, err := view.GetString("name")
	if !err.Ok() {
		t.Fatalf("View().GetString() error: %v", err)
	}
	if value != "kumo" {
		t.Fatalf("View().GetString() = %q, want %q", value, "kumo")
	}

	cfg.SetString("name", "updated")

	value, err = view.GetString("name")
	if !err.Ok() {
		t.Fatalf("View().GetString() error after update: %v", err)
	}
	if value != "updated" {
		t.Fatalf("View did not observe update: got %q", value)
	}
}

func TestViperConfigSub(t *testing.T) {
	cfg := NewViperConfig("root")
	cfg.SetString("database.host", "localhost")
	cfg.SetInt("database.port", 5432)
	cfg.SetString("server.name", "api")

	sub := cfg.Sub("database")
	if sub == nil {
		t.Fatal("Sub(database) returned nil")
	}

	if sub.Name() != "root.database" {
		t.Fatalf("Sub().Name() = %q, want %q",
			sub.Name(), "root.database")
	}

	host, err := sub.GetString("host")
	if !err.Ok() {
		t.Fatalf("Sub().GetString(host) error: %v", err)
	}
	if host != "localhost" {
		t.Fatalf("host = %q, want localhost", host)
	}

	port, err := sub.GetInt("port")
	if !err.Ok() {
		t.Fatalf("Sub().GetInt(port) error: %v", err)
	}
	if port != 5432 {
		t.Fatalf("port = %d, want 5432", port)
	}

	if cfg.Sub("missing") != nil {
		t.Fatal("Sub(missing) should return nil")
	}
}

func TestViperConfigClone(t *testing.T) {
	cfg := NewViperConfig("original")
	cfg.SetString("name", "kumo")
	cfg.SetInt("database.port", 5432)
	cfg.SetRaw("database.options", map[string]any{
		"ssl": true,
	})

	cloned := cfg.Clone()
	if cloned == nil {
		t.Fatal("Clone() returned nil")
	}
	if cloned.Name() != cfg.Name() {
		t.Fatalf("Clone().Name() = %q, want %q",
			cloned.Name(), cfg.Name())
	}

	// Changes to the clone must not affect the original.
	cloned.SetString("name", "cloned")
	cloned.SetInt("database.port", 3306)

	value, err := cfg.GetString("name")
	if !err.Ok() {
		t.Fatal(err)
	}
	if value != "kumo" {
		t.Fatalf("original name changed: %q", value)
	}

	port, err := cfg.GetInt("database.port")
	if !err.Ok() {
		t.Fatal(err)
	}
	if port != 5432 {
		t.Fatalf("original port changed: %d", port)
	}

	// Changes to the original must not affect the clone.
	cfg.SetString("name", "original-updated")

	value, err = cloned.GetString("name")
	if !err.Ok() {
		t.Fatal(err)
	}
	if value != "cloned" {
		t.Fatalf("clone name changed unexpectedly: %q", value)
	}
}

func TestViperConfigViewClone(t *testing.T) {
	cfg := NewViperConfig("test")
	cfg.SetString("name", "kumo")

	cloned := cfg.View().Clone()
	if cloned == nil {
		t.Fatal("View().Clone() returned nil")
	}

	cloned.SetString("name", "cloned")

	value, err := cfg.GetString("name")
	if !err.Ok() {
		t.Fatal(err)
	}
	if value != "kumo" {
		t.Fatalf("original value changed: %q", value)
	}
}

func TestViperConfigToString(t *testing.T) {
	cfg := NewViperConfig("test")
	cfg.SetString("name", "kumo")
	cfg.SetInt("port", 8080)

	result := cfg.ToString()
	if result == "" {
		t.Fatal("ToString() returned empty string")
	}

	var data map[string]any
	if err := json.Unmarshal([]byte(result), &data); err != nil {
		t.Fatalf("ToString() returned invalid JSON: %v", err)
	}

	if data["name"] != "kumo" {
		t.Fatalf("name = %#v, want kumo", data["name"])
	}
	if data["port"] != float64(8080) {
		t.Fatalf("port = %#v, want 8080", data["port"])
	}
}

func TestViperConfigLoadString(t *testing.T) {
	tests := []struct {
		name    string
		content string
		key     string
		want    string
	}{
		{
			name: "yaml",
			content: `
server:
  name: kumo
`,
			key:  "server.name",
			want: "kumo",
		},
		{
			name: "json",
			content: `{
  "server": {
    "name": "kumo"
  }
}`,
			key:  "server.name",
			want: "kumo",
		},
		{
			name: "toml",
			content: `
[server]
name = "kumo"
`,
			key:  "server.name",
			want: "kumo",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := NewViperConfig("test")

			if err := cfg.LoadString(tt.content); !err.Ok() {
				t.Fatalf("LoadString() error: %v", err)
			}

			got, err := cfg.GetString(tt.key)
			if !err.Ok() {
				t.Fatalf("GetString(%q) error: %v", tt.key, err)
			}
			if got != tt.want {
				t.Fatalf("GetString(%q) = %q, want %q",
					tt.key, got, tt.want)
			}
		})
	}
}

func TestViperConfigLoadStringInvalid(t *testing.T) {
	cfg := NewViperConfig("test")

	err := cfg.LoadString("")
	if err.Ok() {
		t.Fatal("LoadString(empty) expected an error")
	}

	err = cfg.LoadString("not: [valid: yaml")
	if err.Ok() {
		t.Fatal("LoadString(invalid YAML) expected an error")
	}
}

func TestViperConfigLoadFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")

	content := `
server:
  name: kumo
  port: 8080
`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg := NewViperConfig("test")
	if err := cfg.LoadFile(path); !err.Ok() {
		t.Fatalf("LoadFile() error: %v", err)
	}

	name, err := cfg.GetString("server.name")
	if !err.Ok() {
		t.Fatal(err)
	}
	if name != "kumo" {
		t.Fatalf("server.name = %q, want kumo", name)
	}

	port, err := cfg.GetInt("server.port")
	if !err.Ok() {
		t.Fatal(err)
	}
	if port != 8080 {
		t.Fatalf("server.port = %d, want 8080", port)
	}
}

func TestViperConfigLoadFileNotFound(t *testing.T) {
	cfg := NewViperConfig("test")

	err := cfg.LoadFile(filepath.Join(t.TempDir(), "missing.yaml"))
	if err.Ok() {
		t.Fatal("LoadFile() expected an error for missing file")
	}
}

func TestViperConfigDump(t *testing.T) {
	tests := []struct {
		name string
		ext  string
	}{
		{name: "yaml", ext: ".yaml"},
		{name: "json", ext: ".json"},
		{name: "toml", ext: ".toml"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := NewViperConfig("test")
			cfg.SetString("server.name", "kumo")
			cfg.SetInt("server.port", 8080)

			path := filepath.Join(t.TempDir(), "config"+tt.ext)

			if err := cfg.Dump(path); !err.Ok() {
				t.Fatalf("Dump() error: %v", err)
			}

			if _, err := os.Stat(path); err != nil {
				t.Fatalf("Dump() did not create file: %v", err)
			}

			loaded := NewViperConfig("loaded")
			if err := loaded.LoadFile(path); !err.Ok() {
				t.Fatalf("LoadFile() after Dump() error: %v", err)
			}

			name, err := loaded.GetString("server.name")
			if !err.Ok() {
				t.Fatal(err)
			}
			if name != "kumo" {
				t.Fatalf("server.name = %q, want kumo", name)
			}

			port, err := loaded.GetInt("server.port")
			if !err.Ok() {
				t.Fatal(err)
			}
			if port != 8080 {
				t.Fatalf("server.port = %d, want 8080", port)
			}
		})
	}
}

func TestViperConfigDumpUnknownExtension(t *testing.T) {
	cfg := NewViperConfig("test")
	cfg.SetString("name", "kumo")

	path := filepath.Join(t.TempDir(), "config.unknown")
	if err := cfg.Dump(path); !err.Ok() {
		t.Fatalf("Dump() with unknown extension error: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) == 0 {
		t.Fatal("Dump() created an empty file")
	}
}

func TestViperConfigObserveEmptyPath(t *testing.T) {
	cfg := NewViperConfig("test")

	err := cfg.Observe("")
	if err.Ok() {
		t.Fatal("Observe(empty path) expected an error")
	}
}

func TestViperConfigCloneNestedValues(t *testing.T) {
	cfg := NewViperConfig("original")

	cfg.SetRaw("nested", map[string]any{
		"name":  "original",
		"items": []any{"first", "second"},
	})

	cloned := cfg.Clone()

	// Mutate nested values obtained from the clone.
	clonedRaw, err := cloned.GetRaw("nested")
	if !err.Ok() {
		t.Fatal(err)
	}

	clonedMap, ok := clonedRaw.(map[string]any)
	if !ok {
		t.Fatalf("clone nested type = %T, want map[string]any", clonedRaw)
	}

	clonedMap["name"] = "cloned"
	clonedItems, ok := clonedMap["items"].([]any)
	if !ok {
		t.Fatalf("clone items type = %T, want []any", clonedMap["items"])
	}
	clonedItems[0] = "changed"

	// The original must remain unchanged.
	originalRaw, err := cfg.GetRaw("nested")
	if !err.Ok() {
		t.Fatal(err)
	}

	originalMap := originalRaw.(map[string]any)
	if originalMap["name"] != "original" {
		t.Fatalf("original nested name changed: %v", originalMap["name"])
	}

	originalItems := originalMap["items"].([]any)
	if originalItems[0] != "first" {
		t.Fatalf("original nested items changed: %v", originalItems)
	}

	// Mutate the original and verify the clone remains independent.
	originalMap["name"] = "original-updated"
	originalItems[1] = "updated"

	if clonedMap["name"] != "cloned" {
		t.Fatalf("clone nested name changed unexpectedly: %v", clonedMap["name"])
	}
	if clonedItems[1] != "second" {
		t.Fatalf("clone nested items changed unexpectedly: %v", clonedItems)
	}
}

func TestViperConfigViewSubIndependentCopy(t *testing.T) {
	cfg := NewViperConfig("root")
	cfg.SetString("database.host", "localhost")
	cfg.SetInt("database.port", 5432)
	cfg.SetRaw("database.options", map[string]any{
		"ssl":   true,
		"items": []any{"first", "second"},
	})

	sub := cfg.View().Sub("database")
	if sub == nil {
		t.Fatal("View().Sub(database) returned nil")
	}

	// 修改子配置，不应影响原配置。
	sub.SetString("host", "remote")
	sub.SetInt("port", 3306)

	raw, err := sub.GetRaw("options")
	if !err.Ok() {
		t.Fatal(err)
	}
	options := raw.(map[string]any)
	options["ssl"] = false
	options["items"].([]any)[0] = "changed"

	host, err := cfg.GetString("database.host")
	if !err.Ok() {
		t.Fatal(err)
	}
	if host != "localhost" {
		t.Fatalf("original host changed: %q", host)
	}

	port, err := cfg.GetInt("database.port")
	if !err.Ok() {
		t.Fatal(err)
	}
	if port != 5432 {
		t.Fatalf("original port changed: %d", port)
	}

	raw, err = cfg.GetRaw("database.options")
	if !err.Ok() {
		t.Fatal(err)
	}
	original := raw.(map[string]any)

	if original["ssl"] != true {
		t.Fatalf("original ssl changed: %v", original["ssl"])
	}
	if original["items"].([]any)[0] != "first" {
		t.Fatalf("original items changed: %v", original["items"])
	}

	cfg.SetString("database.host", "updated")

	host, err = sub.GetString("host")
	if !err.Ok() {
		t.Fatal(err)
	}
	if host != "remote" {
		t.Fatalf("sub host changed unexpectedly: %q", host)
	}
}

func TestViperConfigViewCloneNestedValues(t *testing.T) {
	v := engine.New()
	v.Set("options", map[string]any{
		"name":   "original",
		"nested": map[string]any{"value": "original"},
		"items": []any{
			"original",
			map[string]any{"value": "original"},
		},
	})

	cfg := newViperConfig(v, "test")
	clone := cfg.View().Clone().(*viperConfig)

	cloneOptions := clone.v.Get("options").(map[string]any)
	cloneOptions["name"] = "clone"
	cloneOptions["nested"].(map[string]any)["value"] = "clone"
	cloneOptions["items"].([]any)[0] = "clone"
	cloneOptions["items"].([]any)[1].(map[string]any)["value"] = "clone"

	originalOptions := cfg.v.Get("options").(map[string]any)

	if got := originalOptions["name"]; got != "original" {
		t.Fatalf("original name changed: got %v", got)
	}
	if got := originalOptions["nested"].(map[string]any)["value"]; got != "original" {
		t.Fatalf("original nested value changed: got %v", got)
	}
	if got := originalOptions["items"].([]any)[0]; got != "original" {
		t.Fatalf("original slice value changed: got %v", got)
	}
	if got := originalOptions["items"].([]any)[1].(map[string]any)["value"]; got != "original" {
		t.Fatalf("original nested slice value changed: got %v", got)
	}

	originalOptions["nested"].(map[string]any)["value"] = "updated"
	cloneOptions = clone.v.Get("options").(map[string]any)

	if got := cloneOptions["nested"].(map[string]any)["value"]; got != "clone" {
		t.Fatalf("clone changed after original mutation: got %v", got)
	}
}

func TestViperConfigViewDump(t *testing.T) {
	v := engine.New()
	v.Set("server", map[string]any{
		"host": "localhost",
		"port": 8080,
	})

	cfg := newViperConfig(v, "test")
	before := cloneConfigMap(cfg.v.AllSettings())
	path := filepath.Join(t.TempDir(), "config.yaml")

	requireOK(t, cfg.View().Dump(path))

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read dumped config: %v", err)
	}

	content := string(data)
	if !strings.Contains(content, "localhost") {
		t.Fatalf("dumped config missing host: %s", content)
	}
	if !strings.Contains(content, "8080") {
		t.Fatalf("dumped config missing port: %s", content)
	}

	after := cfg.v.AllSettings()
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("view dump changed source configuration:\nbefore: %#v\nafter: %#v", before, after)
	}
}
