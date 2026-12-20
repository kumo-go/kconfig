package kconfig

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/kumo-go/kconfig/identity"
)

func TestNewEngineConfig(t *testing.T) {
	cfg := NewEngineConfig("test")

	if cfg == nil {
		t.Fatal("NewEngineConfig returned nil")
	}
	if cfg.Name() != "test" {
		t.Fatalf("Name() = %q, want %q", cfg.Name(), "test")
	}
	if cfg.Type() != identity.UnknownType {
		t.Fatalf("Type() = %v, want UnknownType", cfg.Type())
	}
}

func TestEngineConfigSetAndGet(t *testing.T) {
	cfg := NewEngineConfig("test")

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
				v, st := cfg.GetRaw(key)
				return v, st.Ok()
			},
		},
		{
			name: "bool",
			key:  "enabled",
			want: true,
			get: func(key string) (any, bool) {
				v, st := cfg.GetBool(key)
				return v, st.Ok()
			},
		},
		{
			name: "int",
			key:  "count",
			want: 42,
			get: func(key string) (any, bool) {
				v, st := cfg.GetInt(key)
				return v, st.Ok()
			},
		},
		{
			name: "float",
			key:  "ratio",
			want: 1.5,
			get: func(key string) (any, bool) {
				v, st := cfg.GetFloat(key)
				return v, st.Ok()
			},
		},
		{
			name: "string",
			key:  "name",
			want: "kumo",
			get: func(key string) (any, bool) {
				v, st := cfg.GetString(key)
				return v, st.Ok()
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

func TestEngineConfigGetRawNotFound(t *testing.T) {
	cfg := NewEngineConfig("test")

	value, st := cfg.GetRaw("missing")
	if st.Ok() {
		t.Fatal("GetRaw() expected an error for missing key")
	}
	if value != nil {
		t.Fatalf("GetRaw() value = %#v, want nil", value)
	}
}

func TestEngineConfigExists(t *testing.T) {
	cfg := NewEngineConfig("test")
	cfg.SetString("existing", "value")

	if !cfg.Exists("existing") {
		t.Fatal("Exists() = false, want true")
	}
	if cfg.Exists("missing") {
		t.Fatal("Exists() = true for missing key")
	}
}

func TestEngineConfigType(t *testing.T) {
	cfg := NewEngineConfig("test")

	if got := cfg.Type(); got != identity.UnknownType {
		t.Fatalf("initial Type() = %v, want UnknownType", got)
	}

	if st := cfg.LoadString("name: kumo", identity.YamlType); !st.Ok() {
		t.Fatalf("LoadString() error: %v", st)
	}

	if got := cfg.Type(); got != identity.YamlType {
		t.Fatalf("Type() = %v, want YamlType", got)
	}

	if got := cfg.View().Type(); got != identity.YamlType {
		t.Fatalf("View().Type() = %v, want YamlType", got)
	}

	if got := cfg.Clone().Type(); got != identity.YamlType {
		t.Fatalf("Clone().Type() = %v, want YamlType", got)
	}

	sub := cfg.Sub("missing")
	if sub != nil {
		t.Fatal("Sub(missing) should return nil")
	}
}

func TestEngineConfigContainPrefix(t *testing.T) {
	cfg := NewEngineConfig("test")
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

func TestEngineConfigContainPrefixEmpty(t *testing.T) {
	cfg := NewEngineConfig("empty")

	if cfg.ContainPrefix("") {
		t.Fatal("ContainPrefix(\"\") = true for empty configuration")
	}
}

func TestEngineConfigView(t *testing.T) {
	cfg := NewEngineConfig("test")
	cfg.SetString("name", "kumo")

	view := cfg.View()
	if view == nil {
		t.Fatal("View() returned nil")
	}

	if view.Name() != cfg.Name() {
		t.Fatalf("View().Name() = %q, want %q", view.Name(), cfg.Name())
	}

	value, st := view.GetString("name")
	if !st.Ok() {
		t.Fatalf("View().GetString() error: %v", st)
	}
	if value != "kumo" {
		t.Fatalf("View().GetString() = %q, want kumo", value)
	}

	cfg.SetString("name", "updated")

	value, st = view.GetString("name")
	if !st.Ok() {
		t.Fatalf("View().GetString() after update error: %v", st)
	}
	if value != "updated" {
		t.Fatalf("View did not observe update: got %q", value)
	}
}

func TestEngineConfigSub(t *testing.T) {
	cfg := NewEngineConfig("root")
	cfg.SetString("database.host", "localhost")
	cfg.SetInt("database.port", 5432)
	cfg.SetString("server.name", "api")

	sub := cfg.Sub("database")
	if sub == nil {
		t.Fatal("Sub(database) returned nil")
	}

	if sub.Name() != "root.database" {
		t.Fatalf("Sub().Name() = %q, want root.database", sub.Name())
	}

	host, st := sub.GetString("host")
	if !st.Ok() {
		t.Fatalf("Sub().GetString(host) error: %v", st)
	}
	if host != "localhost" {
		t.Fatalf("host = %q, want localhost", host)
	}

	port, st := sub.GetInt("port")
	if !st.Ok() {
		t.Fatalf("Sub().GetInt(port) error: %v", st)
	}
	if port != 5432 {
		t.Fatalf("port = %d, want 5432", port)
	}

	if sub.Type() != cfg.Type() {
		t.Fatalf("Sub().Type() = %v, want %v", sub.Type(), cfg.Type())
	}

	if cfg.Sub("missing") != nil {
		t.Fatal("Sub(missing) should return nil")
	}
}

func TestEngineConfigSubIndependentCopy(t *testing.T) {
	cfg := NewEngineConfig("root")
	cfg.SetString("database.host", "localhost")
	cfg.SetInt("database.port", 5432)

	sub := cfg.Sub("database")
	if sub == nil {
		t.Fatal("Sub(database) returned nil")
	}

	sub.SetString("host", "remote")
	sub.SetInt("port", 3306)

	host, st := cfg.GetString("database.host")
	if !st.Ok() {
		t.Fatal(st)
	}
	if host != "localhost" {
		t.Fatalf("original host changed: %q", host)
	}

	port, st := cfg.GetInt("database.port")
	if !st.Ok() {
		t.Fatal(st)
	}
	if port != 5432 {
		t.Fatalf("original port changed: %d", port)
	}

	cfg.SetString("database.host", "updated")

	host, st = sub.GetString("host")
	if !st.Ok() {
		t.Fatal(st)
	}
	if host != "remote" {
		t.Fatalf("sub host changed unexpectedly: %q", host)
	}
}

func TestEngineConfigClone(t *testing.T) {
	cfg := NewEngineConfig("original")
	cfg.SetString("name", "kumo")
	cfg.SetInt("database.port", 5432)

	cloned := cfg.Clone()
	if cloned == nil {
		t.Fatal("Clone() returned nil")
	}

	if cloned.Name() != cfg.Name() {
		t.Fatalf("Clone().Name() = %q, want %q",
			cloned.Name(), cfg.Name())
	}
	if cloned.Type() != cfg.Type() {
		t.Fatalf("Clone().Type() = %v, want %v",
			cloned.Type(), cfg.Type())
	}

	cloned.SetString("name", "cloned")
	cloned.SetInt("database.port", 3306)

	value, st := cfg.GetString("name")
	if !st.Ok() {
		t.Fatal(st)
	}
	if value != "kumo" {
		t.Fatalf("original name changed: %q", value)
	}

	port, st := cfg.GetInt("database.port")
	if !st.Ok() {
		t.Fatal(st)
	}
	if port != 5432 {
		t.Fatalf("original port changed: %d", port)
	}

	cfg.SetString("name", "original-updated")

	value, st = cloned.GetString("name")
	if !st.Ok() {
		t.Fatal(st)
	}
	if value != "cloned" {
		t.Fatalf("clone name changed unexpectedly: %q", value)
	}
}

func TestEngineConfigCloneNestedValues(t *testing.T) {
	nested := map[string]any{
		"name": "original",
		"data": map[string]any{
			"value": "original",
		},
		"items": []any{"first", "second"},
	}

	cfg := NewEngineConfig("original")
	cfg.SetRaw("nested", nested)

	cloned := cfg.Clone()

	// 修改传入配置的嵌套对象，Clone 不应受到影响。
	nested["name"] = "changed"
	nested["data"].(map[string]any)["value"] = "changed"
	nested["items"].([]any)[0] = "changed"

	raw, st := cloned.GetRaw("nested")
	if !st.Ok() {
		t.Fatal(st)
	}

	clonedMap, ok := raw.(map[string]any)
	if !ok {
		t.Fatalf("nested type = %T, want map[string]any", raw)
	}

	if clonedMap["name"] != "original" {
		t.Fatalf("clone name = %v, want original", clonedMap["name"])
	}
	if clonedMap["data"].(map[string]any)["value"] != "original" {
		t.Fatalf("clone nested value = %v, want original",
			clonedMap["data"].(map[string]any)["value"])
	}
	if clonedMap["items"].([]any)[0] != "first" {
		t.Fatalf("clone first item = %v, want first",
			clonedMap["items"].([]any)[0])
	}

	// 修改原配置，不应影响 Clone。
	cfg.SetRaw("nested", map[string]any{
		"name": "updated",
	})

	raw, st = cloned.GetRaw("nested")
	if !st.Ok() {
		t.Fatal(st)
	}

	clonedMap = raw.(map[string]any)
	if clonedMap["name"] != "original" {
		t.Fatalf("clone changed after original mutation: %v",
			clonedMap["name"])
	}
}

func TestEngineConfigViewClone(t *testing.T) {
	cfg := NewEngineConfig("test")
	cfg.SetString("name", "kumo")

	cloned := cfg.View().Clone()
	if cloned == nil {
		t.Fatal("View().Clone() returned nil")
	}

	cloned.SetString("name", "cloned")

	value, st := cfg.GetString("name")
	if !st.Ok() {
		t.Fatal(st)
	}
	if value != "kumo" {
		t.Fatalf("original value changed: %q", value)
	}
}

func TestEngineConfigToString(t *testing.T) {
	cfg := NewEngineConfig("test")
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

func TestEngineConfigLoadString(t *testing.T) {
	tests := []struct {
		name       string
		content    string
		configType identity.ConfigType
		key        string
		want       string
	}{
		{
			name: "yaml",
			content: `
server:
  name: kumo
`,
			configType: identity.YamlType,
			key:        "server.name",
			want:       "kumo",
		},
		{
			name: "json",
			content: `{
  "server": {
    "name": "kumo"
  }
}`,
			configType: identity.JsonType,
			key:        "server.name",
			want:       "kumo",
		},
		{
			name: "toml",
			content: `
[server]
name = "kumo"
`,
			configType: identity.TomlType,
			key:        "server.name",
			want:       "kumo",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := NewEngineConfig("test")

			if st := cfg.LoadString(tt.content, tt.configType); !st.Ok() {
				t.Fatalf("LoadString() error: %v", st)
			}

			got, st := cfg.GetString(tt.key)
			if !st.Ok() {
				t.Fatalf("GetString(%q) error: %v", tt.key, st)
			}
			if got != tt.want {
				t.Fatalf("GetString(%q) = %q, want %q",
					tt.key, got, tt.want)
			}

			if cfg.Type() != tt.configType {
				t.Fatalf("Type() = %v, want %v",
					cfg.Type(), tt.configType)
			}
		})
	}
}

func TestEngineConfigLoadStringAutoDetect(t *testing.T) {
	cfg := NewEngineConfig("test")

	content := `{
  "server": {
    "name": "kumo"
  }
}`

	if st := cfg.LoadString(content, identity.AutoDetectType); !st.Ok() {
		t.Fatalf("LoadString(AutoDetectType) error: %v", st)
	}

	name, st := cfg.GetString("server.name")
	if !st.Ok() {
		t.Fatalf("GetString() error: %v", st)
	}
	if name != "kumo" {
		t.Fatalf("server.name = %q, want kumo", name)
	}

	if cfg.Type() != identity.JsonType {
		t.Fatalf("Type() = %v, want JsonType", cfg.Type())
	}
}

func TestEngineConfigLoadStringInvalid(t *testing.T) {
	tests := []struct {
		name       string
		content    string
		configType identity.ConfigType
	}{
		{
			name:       "empty_auto_detect",
			content:    "",
			configType: identity.AutoDetectType,
		},
		{
			name:       "invalid_yaml",
			content:    "not: [valid: yaml",
			configType: identity.YamlType,
		},
		{
			name:       "unknown_type",
			content:    "name: kumo",
			configType: identity.UnknownType,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := NewEngineConfig("test")

			st := cfg.LoadString(tt.content, tt.configType)
			if st.Ok() {
				t.Fatal("LoadString() expected an error")
			}
		})
	}
}

func TestEngineConfigLoadStringPreservesConfigOnFailure(t *testing.T) {
	cfg := NewEngineConfig("test")

	if st := cfg.LoadString("name: original", identity.YamlType); !st.Ok() {
		t.Fatalf("initial LoadString() error: %v", st)
	}

	st := cfg.LoadString("not: [valid: yaml", identity.YamlType)
	if st.Ok() {
		t.Fatal("LoadString(invalid YAML) expected an error")
	}

	name, st := cfg.GetString("name")
	if !st.Ok() {
		t.Fatalf("GetString() error: %v", st)
	}
	if name != "original" {
		t.Fatalf("configuration changed after failed load: %q", name)
	}

	if cfg.Type() != identity.YamlType {
		t.Fatalf("Type() = %v, want YamlType", cfg.Type())
	}
}

func TestEngineConfigDump(t *testing.T) {
	tests := []struct {
		name       string
		configType identity.ConfigType
	}{
		{name: "yaml", configType: identity.YamlType},
		{name: "json", configType: identity.JsonType},
		{name: "toml", configType: identity.TomlType},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := NewEngineConfig("test")
			cfg.SetString("server.name", "kumo")
			cfg.SetInt("server.port", 8080)

			content, st := cfg.Dump(tt.configType)
			if !st.Ok() {
				t.Fatalf("Dump() error: %v", st)
			}
			if content == "" {
				t.Fatal("Dump() returned empty content")
			}

			loaded := NewEngineConfig("loaded")
			if st := loaded.LoadString(content, tt.configType); !st.Ok() {
				t.Fatalf("LoadString() after Dump() error: %v", st)
			}

			name, st := loaded.GetString("server.name")
			if !st.Ok() {
				t.Fatal(st)
			}
			if name != "kumo" {
				t.Fatalf("server.name = %q, want kumo", name)
			}

			port, st := loaded.GetInt("server.port")
			if !st.Ok() {
				t.Fatal(st)
			}
			if port != 8080 {
				t.Fatalf("server.port = %d, want 8080", port)
			}
		})
	}
}

func TestEngineConfigDumpInvalidType(t *testing.T) {
	cfg := NewEngineConfig("test")
	cfg.SetString("name", "kumo")

	tests := []struct {
		name       string
		configType identity.ConfigType
	}{
		{name: "auto_detect", configType: identity.AutoDetectType},
		{name: "unknown", configType: identity.UnknownType},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, st := cfg.Dump(tt.configType)
			if st.Ok() {
				t.Fatal("Dump() expected an error")
			}
		})
	}
}

func TestEngineConfigViewDump(t *testing.T) {
	cfg := NewEngineConfig("test")
	cfg.SetString("server.host", "localhost")
	cfg.SetInt("server.port", 8080)

	before := cfg.ToString()

	content, st := cfg.View().Dump(identity.YamlType)
	if !st.Ok() {
		t.Fatalf("View().Dump() error: %v", st)
	}

	if !strings.Contains(content, "localhost") {
		t.Fatalf("dumped config missing host: %s", content)
	}
	if !strings.Contains(content, "8080") {
		t.Fatalf("dumped config missing port: %s", content)
	}

	after := cfg.ToString()
	if before != after {
		t.Fatalf("View().Dump() changed source configuration:\nbefore: %s\nafter: %s",
			before, after)
	}
}

func TestEngineConfigViewDumpFormats(t *testing.T) {
	cfg := NewEngineConfig("test")
	cfg.SetString("server.name", "kumo")

	view := cfg.View()

	tests := []struct {
		name       string
		configType identity.ConfigType
	}{
		{name: "yaml", configType: identity.YamlType},
		{name: "json", configType: identity.JsonType},
		{name: "toml", configType: identity.TomlType},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			content, st := view.Dump(tt.configType)
			if !st.Ok() {
				t.Fatalf("View().Dump() error: %v", st)
			}
			if content == "" {
				t.Fatal("View().Dump() returned empty content")
			}
		})
	}
}
