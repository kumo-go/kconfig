package kconfig

import (
	"testing"

	"github.com/kumo-go/status"
)

func newTestConfigHelper(t *testing.T) *ConfigHelper {
	t.Helper()

	return &ConfigHelper{
		ConfigCore: NewEngineConfig("test"),
	}
}

func requireOK(t *testing.T, st status.Status) {
	t.Helper()
	if !st.Ok() {
		t.Fatalf("expected OK status, got: %v", st)
	}
}

func requireNotFound(t *testing.T, st status.Status) {
	t.Helper()
	if st.Ok() || !st.IsNotFoundError() {
		t.Fatalf("expected NotFound status, got: %v", st)
	}
}

func requireAlreadyExists(t *testing.T, st status.Status) {
	t.Helper()
	if st.Ok() || !st.IsAlreadyExistsError() {
		t.Fatalf("expected AlreadyExists status, got: %v", st)
	}
}

// Clone

func TestConfigHelperClone(t *testing.T) {
	helper := newTestConfigHelper(t)

	helper.ConfigCore.SetString("name", "original")
	helper.ConfigCore.SetInt("port", 8080)

	cloned := helper.Clone()
	if cloned == nil {
		t.Fatal("Clone returned nil")
	}

	value, st := cloned.GetString("name")
	requireOK(t, st)
	if value != "original" {
		t.Fatalf("unexpected cloned name: %q", value)
	}

	// Modifying the clone must not affect the original.
	cloned.SetString("name", "cloned")

	value, st = helper.ConfigCore.GetString("name")
	requireOK(t, st)
	if value != "original" {
		t.Fatalf("original config was modified: %q", value)
	}

	// Modifying the original must not affect the clone.
	helper.ConfigCore.SetInt("port", 9090)

	port, st := cloned.GetInt("port")
	requireOK(t, st)
	if port != 8080 {
		t.Fatalf("cloned config was modified: %d", port)
	}
}

// SetIfNotExists

func TestConfigHelperSetIfNotExists(t *testing.T) {
	helper := newTestConfigHelper(t)

	tests := []struct {
		name  string
		set   func() status.Status
		read  func() (any, status.Status)
		value any
	}{
		{
			name: "raw",
			set: func() status.Status {
				return helper.SetRawIfNotExists("raw", "value")
			},
			read: func() (any, status.Status) {
				return helper.ConfigCore.GetRaw("raw")
			},
			value: "value",
		},
		{
			name: "bool",
			set: func() status.Status {
				return helper.SetBoolIfNotExists("bool", true)
			},
			read: func() (any, status.Status) {
				return helper.ConfigCore.GetBool("bool")
			},
			value: true,
		},
		{
			name: "int",
			set: func() status.Status {
				return helper.SetIntIfNotExists("int", 123)
			},
			read: func() (any, status.Status) {
				return helper.ConfigCore.GetInt("int")
			},
			value: 123,
		},
		{
			name: "float",
			set: func() status.Status {
				return helper.SetFloatIfNotExists("float", 1.25)
			},
			read: func() (any, status.Status) {
				return helper.ConfigCore.GetFloat("float")
			},
			value: 1.25,
		},
		{
			name: "string",
			set: func() status.Status {
				return helper.SetStringIfNotExists("string", "hello")
			},
			read: func() (any, status.Status) {
				return helper.ConfigCore.GetString("string")
			},
			value: "hello",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireOK(t, tt.set())

			got, st := tt.read()
			requireOK(t, st)
			if got != tt.value {
				t.Fatalf("expected %v, got %v", tt.value, got)
			}

			requireAlreadyExists(t, tt.set())
		})
	}
}

// SetIfExists

func TestConfigHelperSetIfExists(t *testing.T) {
	helper := newTestConfigHelper(t)

	tests := []struct {
		name  string
		key   string
		init  func()
		set   func() status.Status
		read  func() (any, status.Status)
		value any
	}{
		{
			name: "raw",
			key:  "raw",
			init: func() {
				helper.ConfigCore.SetRaw("raw", "old")
			},
			set: func() status.Status {
				return helper.SetRawIfExists("raw", "new")
			},
			read: func() (any, status.Status) {
				return helper.ConfigCore.GetRaw("raw")
			},
			value: "new",
		},
		{
			name: "bool",
			key:  "bool",
			init: func() {
				helper.ConfigCore.SetBool("bool", false)
			},
			set: func() status.Status {
				return helper.SetBoolIfExists("bool", true)
			},
			read: func() (any, status.Status) {
				return helper.ConfigCore.GetBool("bool")
			},
			value: true,
		},
		{
			name: "int",
			key:  "int",
			init: func() {
				helper.ConfigCore.SetInt("int", 1)
			},
			set: func() status.Status {
				return helper.SetIntIfExists("int", 2)
			},
			read: func() (any, status.Status) {
				return helper.ConfigCore.GetInt("int")
			},
			value: 2,
		},
		{
			name: "float",
			key:  "float",
			init: func() {
				helper.ConfigCore.SetFloat("float", 1)
			},
			set: func() status.Status {
				return helper.SetFloatIfExists("float", 2.5)
			},
			read: func() (any, status.Status) {
				return helper.ConfigCore.GetFloat("float")
			},
			value: 2.5,
		},
		{
			name: "string",
			key:  "string",
			init: func() {
				helper.ConfigCore.SetString("string", "old")
			},
			set: func() status.Status {
				return helper.SetStringIfExists("string", "new")
			},
			read: func() (any, status.Status) {
				return helper.ConfigCore.GetString("string")
			},
			value: "new",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.init()
			requireOK(t, tt.set())

			got, st := tt.read()
			requireOK(t, st)
			if got != tt.value {
				t.Fatalf("expected %v, got %v", tt.value, got)
			}
		})
	}
}

func TestConfigHelperSetIfExistsNotFound(t *testing.T) {
	helper := newTestConfigHelper(t)

	tests := []struct {
		name string
		set  func() status.Status
	}{
		{
			name: "raw",
			set: func() status.Status {
				return helper.SetRawIfExists("missing", "value")
			},
		},
		{
			name: "bool",
			set: func() status.Status {
				return helper.SetBoolIfExists("missing", true)
			},
		},
		{
			name: "int",
			set: func() status.Status {
				return helper.SetIntIfExists("missing", 1)
			},
		},
		{
			name: "float",
			set: func() status.Status {
				return helper.SetFloatIfExists("missing", 1)
			},
		},
		{
			name: "string",
			set: func() status.Status {
				return helper.SetStringIfExists("missing", "value")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireNotFound(t, tt.set())
			if helper.ConfigCore.Exists("missing") {
				t.Fatal("missing key was unexpectedly created")
			}
		})
	}
}

// GetOrDefault

func TestConfigHelperGetOrDefault(t *testing.T) {
	helper := newTestConfigHelper(t)

	helper.ConfigCore.SetRaw("raw", "value")
	helper.ConfigCore.SetBool("bool", true)
	helper.ConfigCore.SetInt("int", 10)
	helper.ConfigCore.SetFloat("float", 1.5)
	helper.ConfigCore.SetString("string", "hello")

	tests := []struct {
		name string
		got  any
		want any
	}{
		{"raw", helper.GetRawOrDefault("raw", "default"), "value"},
		{"bool", helper.GetBoolOrDefault("bool", false), true},
		{"int", helper.GetIntOrDefault("int", 0), 10},
		{"float", helper.GetFloatOrDefault("float", 0), 1.5},
		{"string", helper.GetStringOrDefault("string", "default"), "hello"},
		{"raw default", helper.GetRawOrDefault("missing", "default"), "default"},
		{"bool default", helper.GetBoolOrDefault("missing", true), true},
		{"int default", helper.GetIntOrDefault("missing", 99), 99},
		{"float default", helper.GetFloatOrDefault("missing", 9.9), 9.9},
		{"string default", helper.GetStringOrDefault("missing", "default"), "default"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Fatalf("expected %v, got %v", tt.want, tt.got)
			}
		})
	}
}

// GetOrDie

func TestConfigHelperGetOrDie(t *testing.T) {
	helper := newTestConfigHelper(t)

	helper.ConfigCore.SetRaw("raw", "value")
	helper.ConfigCore.SetBool("bool", true)
	helper.ConfigCore.SetInt("int", 10)
	helper.ConfigCore.SetFloat("float", 1.5)
	helper.ConfigCore.SetString("string", "hello")

	if got := helper.GetRawOrDie("raw"); got != "value" {
		t.Fatalf("unexpected raw value: %v", got)
	}
	if got := helper.GetBoolOrDie("bool"); !got {
		t.Fatal("unexpected bool value")
	}
	if got := helper.GetIntOrDie("int"); got != 10 {
		t.Fatalf("unexpected int value: %d", got)
	}
	if got := helper.GetFloatOrDie("float"); got != 1.5 {
		t.Fatalf("unexpected float value: %v", got)
	}
	if got := helper.GetStringOrDie("string"); got != "hello" {
		t.Fatalf("unexpected string value: %s", got)
	}
}

func TestConfigHelperGetOrDiePanics(t *testing.T) {
	helper := newTestConfigHelper(t)

	tests := []struct {
		name string
		call func()
	}{
		{"raw", func() { helper.GetRawOrDie("missing") }},
		{"bool", func() { helper.GetBoolOrDie("missing") }},
		{"int", func() { helper.GetIntOrDie("missing") }},
		{"float", func() { helper.GetFloatOrDie("missing") }},
		{"string", func() { helper.GetStringOrDie("missing") }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("expected panic")
				}
			}()
			tt.call()
		})
	}
}

// GetAndSet

func TestConfigHelperGetAndSet(t *testing.T) {
	helper := newTestConfigHelper(t)

	helper.ConfigCore.SetRaw("raw", "old")
	helper.ConfigCore.SetBool("bool", false)
	helper.ConfigCore.SetInt("int", 10)
	helper.ConfigCore.SetFloat("float", 1.5)
	helper.ConfigCore.SetString("string", "old")

	tests := []struct {
		name string
		call func() (any, status.Status)
		read func() (any, status.Status)
		want any
		next any
	}{
		{
			name: "raw",
			call: func() (any, status.Status) {
				return helper.GetAndSetRaw("raw", "new")
			},
			read: func() (any, status.Status) {
				return helper.ConfigCore.GetRaw("raw")
			},
			want: "old",
			next: "new",
		},
		{
			name: "bool",
			call: func() (any, status.Status) {
				return helper.GetAndSetBool("bool", true)
			},
			read: func() (any, status.Status) {
				return helper.ConfigCore.GetBool("bool")
			},
			want: false,
			next: true,
		},
		{
			name: "int",
			call: func() (any, status.Status) {
				return helper.GetAndSetInt("int", 20)
			},
			read: func() (any, status.Status) {
				return helper.ConfigCore.GetInt("int")
			},
			want: 10,
			next: 20,
		},
		{
			name: "float",
			call: func() (any, status.Status) {
				return helper.GetAndSetFloat("float", 2.5)
			},
			read: func() (any, status.Status) {
				return helper.ConfigCore.GetFloat("float")
			},
			want: 1.5,
			next: 2.5,
		},
		{
			name: "string",
			call: func() (any, status.Status) {
				return helper.GetAndSetString("string", "new")
			},
			read: func() (any, status.Status) {
				return helper.ConfigCore.GetString("string")
			},
			want: "old",
			next: "new",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			old, st := tt.call()
			requireOK(t, st)

			if old != tt.want {
				t.Fatalf("expected old value %v, got %v", tt.want, old)
			}

			got, st := tt.read()
			requireOK(t, st)
			if got != tt.next {
				t.Fatalf("expected new value %v, got %v", tt.next, got)
			}
		})
	}
}

func TestConfigHelperGetAndSetMissing(t *testing.T) {
	helper := newTestConfigHelper(t)

	tests := []struct {
		name string
		call func() (any, status.Status)
		read func() (any, status.Status)
		want any
	}{
		{
			name: "raw",
			call: func() (any, status.Status) {
				return helper.GetAndSetRaw("raw", "value")
			},
			read: func() (any, status.Status) {
				return helper.ConfigCore.GetRaw("raw")
			},
			want: "value",
		},
		{
			name: "bool",
			call: func() (any, status.Status) {
				return helper.GetAndSetBool("bool", true)
			},
			read: func() (any, status.Status) {
				return helper.ConfigCore.GetBool("bool")
			},
			want: true,
		},
		{
			name: "int",
			call: func() (any, status.Status) {
				return helper.GetAndSetInt("int", 10)
			},
			read: func() (any, status.Status) {
				return helper.ConfigCore.GetInt("int")
			},
			want: 10,
		},
		{
			name: "float",
			call: func() (any, status.Status) {
				return helper.GetAndSetFloat("float", 1.5)
			},
			read: func() (any, status.Status) {
				return helper.ConfigCore.GetFloat("float")
			},
			want: 1.5,
		},
		{
			name: "string",
			call: func() (any, status.Status) {
				return helper.GetAndSetString("string", "value")
			},
			read: func() (any, status.Status) {
				return helper.ConfigCore.GetString("string")
			},
			want: "value",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			old, st := tt.call()
			requireOK(t, st)

			switch old.(type) {
			case nil:
			case bool:
				if old != false {
					t.Fatalf("expected zero value, got %v", old)
				}
			case int:
				if old != 0 {
					t.Fatalf("expected zero value, got %v", old)
				}
			case float64:
				if old != float64(0) {
					t.Fatalf("expected zero value, got %v", old)
				}
			case string:
				if old != "" {
					t.Fatalf("expected zero value, got %v", old)
				}
			default:
				t.Fatalf("unexpected old value type: %T", old)
			}

			got, st := tt.read()
			requireOK(t, st)
			if got != tt.want {
				t.Fatalf("expected %v, got %v", tt.want, got)
			}
		})
	}
}
