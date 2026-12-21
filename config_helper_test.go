package kconfig

import (
	"testing"

	"github.com/kumo-go/status"
)

type helperFixture struct {
	core   ConfigCore
	view   *ConfigView
	writer *ConfigWriter
}

func newTestConfigHelper(t *testing.T) *helperFixture {
	t.Helper()

	core := NewEngineConfig("test")
	if core == nil {
		t.Fatal("NewEngineConfig returned nil")
	}

	return &helperFixture{
		core:   core,
		view:   core.View(),
		writer: core.Writer(),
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

	helper.core.SetString("name", "original")
	helper.core.SetInt("port", 8080)

	cloned := helper.core.Clone()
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

	value, st = helper.core.GetString("name")
	requireOK(t, st)
	if value != "original" {
		t.Fatalf("original config was modified: %q", value)
	}

	// Modifying the original must not affect the clone.
	helper.core.SetInt("port", 9090)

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
				return helper.writer.SetRawIfNotExists("raw", "value")
			},
			read: func() (any, status.Status) {
				return helper.core.GetRaw("raw")
			},
			value: "value",
		},
		{
			name: "bool",
			set: func() status.Status {
				return helper.writer.SetBoolIfNotExists("bool", true)
			},
			read: func() (any, status.Status) {
				return helper.core.GetBool("bool")
			},
			value: true,
		},
		{
			name: "int",
			set: func() status.Status {
				return helper.writer.SetIntIfNotExists("int", 123)
			},
			read: func() (any, status.Status) {
				return helper.core.GetInt("int")
			},
			value: 123,
		},
		{
			name: "float",
			set: func() status.Status {
				return helper.writer.SetFloatIfNotExists("float", 1.25)
			},
			read: func() (any, status.Status) {
				return helper.core.GetFloat("float")
			},
			value: 1.25,
		},
		{
			name: "string",
			set: func() status.Status {
				return helper.writer.SetStringIfNotExists("string", "hello")
			},
			read: func() (any, status.Status) {
				return helper.core.GetString("string")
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
				helper.core.SetRaw("raw", "old")
			},
			set: func() status.Status {
				return helper.writer.SetRawIfExists("raw", "new")
			},
			read: func() (any, status.Status) {
				return helper.core.GetRaw("raw")
			},
			value: "new",
		},
		{
			name: "bool",
			key:  "bool",
			init: func() {
				helper.core.SetBool("bool", false)
			},
			set: func() status.Status {
				return helper.writer.SetBoolIfExists("bool", true)
			},
			read: func() (any, status.Status) {
				return helper.core.GetBool("bool")
			},
			value: true,
		},
		{
			name: "int",
			key:  "int",
			init: func() {
				helper.core.SetInt("int", 1)
			},
			set: func() status.Status {
				return helper.writer.SetIntIfExists("int", 2)
			},
			read: func() (any, status.Status) {
				return helper.core.GetInt("int")
			},
			value: 2,
		},
		{
			name: "float",
			key:  "float",
			init: func() {
				helper.core.SetFloat("float", 1)
			},
			set: func() status.Status {
				return helper.writer.SetFloatIfExists("float", 2.5)
			},
			read: func() (any, status.Status) {
				return helper.core.GetFloat("float")
			},
			value: 2.5,
		},
		{
			name: "string",
			key:  "string",
			init: func() {
				helper.core.SetString("string", "old")
			},
			set: func() status.Status {
				return helper.writer.SetStringIfExists("string", "new")
			},
			read: func() (any, status.Status) {
				return helper.core.GetString("string")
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
				return helper.writer.SetRawIfExists("missing", "value")
			},
		},
		{
			name: "bool",
			set: func() status.Status {
				return helper.writer.SetBoolIfExists("missing", true)
			},
		},
		{
			name: "int",
			set: func() status.Status {
				return helper.writer.SetIntIfExists("missing", 1)
			},
		},
		{
			name: "float",
			set: func() status.Status {
				return helper.writer.SetFloatIfExists("missing", 1)
			},
		},
		{
			name: "string",
			set: func() status.Status {
				return helper.writer.SetStringIfExists("missing", "value")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireNotFound(t, tt.set())
			if helper.core.Exists("missing") {
				t.Fatal("missing key was unexpectedly created")
			}
		})
	}
}

// GetOrDefault

func TestConfigHelperGetOrDefault(t *testing.T) {
	helper := newTestConfigHelper(t)

	helper.core.SetRaw("raw", "value")
	helper.core.SetBool("bool", true)
	helper.core.SetInt("int", 10)
	helper.core.SetFloat("float", 1.5)
	helper.core.SetString("string", "hello")

	tests := []struct {
		name string
		got  any
		want any
	}{
		{"raw", helper.view.GetRawOrDefault("raw", "default"), "value"},
		{"bool", helper.view.GetBoolOrDefault("bool", false), true},
		{"int", helper.view.GetIntOrDefault("int", 0), 10},
		{"float", helper.view.GetFloatOrDefault("float", 0), 1.5},
		{"string", helper.view.GetStringOrDefault("string", "default"), "hello"},
		{"raw default", helper.view.GetRawOrDefault("missing", "default"), "default"},
		{"bool default", helper.view.GetBoolOrDefault("missing", true), true},
		{"int default", helper.view.GetIntOrDefault("missing", 99), 99},
		{"float default", helper.view.GetFloatOrDefault("missing", 9.9), 9.9},
		{"string default", helper.view.GetStringOrDefault("missing", "default"), "default"},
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

	helper.core.SetRaw("raw", "value")
	helper.core.SetBool("bool", true)
	helper.core.SetInt("int", 10)
	helper.core.SetFloat("float", 1.5)
	helper.core.SetString("string", "hello")

	if got := helper.view.GetRawOrDie("raw"); got != "value" {
		t.Fatalf("unexpected raw value: %v", got)
	}
	if got := helper.view.GetBoolOrDie("bool"); !got {
		t.Fatal("unexpected bool value")
	}
	if got := helper.view.GetIntOrDie("int"); got != 10 {
		t.Fatalf("unexpected int value: %d", got)
	}
	if got := helper.view.GetFloatOrDie("float"); got != 1.5 {
		t.Fatalf("unexpected float value: %v", got)
	}
	if got := helper.view.GetStringOrDie("string"); got != "hello" {
		t.Fatalf("unexpected string value: %s", got)
	}
}

func TestConfigHelperGetOrDiePanics(t *testing.T) {
	helper := newTestConfigHelper(t)

	tests := []struct {
		name string
		call func()
	}{
		{"raw", func() { helper.view.GetRawOrDie("missing") }},
		{"bool", func() { helper.view.GetBoolOrDie("missing") }},
		{"int", func() { helper.view.GetIntOrDie("missing") }},
		{"float", func() { helper.view.GetFloatOrDie("missing") }},
		{"string", func() { helper.view.GetStringOrDie("missing") }},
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

	helper.core.SetRaw("raw", "old")
	helper.core.SetBool("bool", false)
	helper.core.SetInt("int", 10)
	helper.core.SetFloat("float", 1.5)
	helper.core.SetString("string", "old")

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
				return helper.writer.GetAndSetRaw("raw", "new")
			},
			read: func() (any, status.Status) {
				return helper.core.GetRaw("raw")
			},
			want: "old",
			next: "new",
		},
		{
			name: "bool",
			call: func() (any, status.Status) {
				return helper.writer.GetAndSetBool("bool", true)
			},
			read: func() (any, status.Status) {
				return helper.core.GetBool("bool")
			},
			want: false,
			next: true,
		},
		{
			name: "int",
			call: func() (any, status.Status) {
				return helper.writer.GetAndSetInt("int", 20)
			},
			read: func() (any, status.Status) {
				return helper.core.GetInt("int")
			},
			want: 10,
			next: 20,
		},
		{
			name: "float",
			call: func() (any, status.Status) {
				return helper.writer.GetAndSetFloat("float", 2.5)
			},
			read: func() (any, status.Status) {
				return helper.core.GetFloat("float")
			},
			want: 1.5,
			next: 2.5,
		},
		{
			name: "string",
			call: func() (any, status.Status) {
				return helper.writer.GetAndSetString("string", "new")
			},
			read: func() (any, status.Status) {
				return helper.core.GetString("string")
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
				return helper.writer.GetAndSetRaw("raw", "value")
			},
			read: func() (any, status.Status) {
				return helper.core.GetRaw("raw")
			},
			want: "value",
		},
		{
			name: "bool",
			call: func() (any, status.Status) {
				return helper.writer.GetAndSetBool("bool", true)
			},
			read: func() (any, status.Status) {
				return helper.core.GetBool("bool")
			},
			want: true,
		},
		{
			name: "int",
			call: func() (any, status.Status) {
				return helper.writer.GetAndSetInt("int", 10)
			},
			read: func() (any, status.Status) {
				return helper.core.GetInt("int")
			},
			want: 10,
		},
		{
			name: "float",
			call: func() (any, status.Status) {
				return helper.writer.GetAndSetFloat("float", 1.5)
			},
			read: func() (any, status.Status) {
				return helper.core.GetFloat("float")
			},
			want: 1.5,
		},
		{
			name: "string",
			call: func() (any, status.Status) {
				return helper.writer.GetAndSetString("string", "value")
			},
			read: func() (any, status.Status) {
				return helper.core.GetString("string")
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
