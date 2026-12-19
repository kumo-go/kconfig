package engine

import (
	"testing"

	"github.com/kumo-go/status"
)

func TestGetEValues(t *testing.T) {
	v := New()

	v.Set("string_value", "hello")
	v.Set("bool_value", true)
	v.Set("int_value", 42)
	v.Set("float_value", 3.14)

	tests := []struct {
		name string
		run  func() (any, status.Status)
		want any
	}{
		{
			name: "string",
			run: func() (any, status.Status) {
				return v.GetStringE("string_value")
			},
			want: "hello",
		},
		{
			name: "bool",
			run: func() (any, status.Status) {
				return v.GetBoolE("bool_value")
			},
			want: true,
		},
		{
			name: "int",
			run: func() (any, status.Status) {
				return v.GetIntE("int_value")
			},
			want: 42,
		},
		{
			name: "float64",
			run: func() (any, status.Status) {
				return v.GetFloat64E("float_value")
			},
			want: 3.14,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, st := tt.run()
			if !st.Ok() {
				t.Fatalf("unexpected status: %v", st)
			}
			if got != tt.want {
				t.Fatalf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestGetEConversions(t *testing.T) {
	v := New()

	v.Set("bool_value", "true")
	v.Set("int_value", "42")
	v.Set("float_value", "3.14")
	v.Set("string_value", 123)

	if got, st := v.GetBoolE("bool_value"); !st.Ok() || got != true {
		t.Fatalf("GetBoolE: got %v, status %v", got, st)
	}

	if got, st := v.GetIntE("int_value"); !st.Ok() || got != 42 {
		t.Fatalf("GetIntE: got %v, status %v", got, st)
	}

	if got, st := v.GetFloat64E("float_value"); !st.Ok() || got != 3.14 {
		t.Fatalf("GetFloat64E: got %v, status %v", got, st)
	}

	if got, st := v.GetStringE("string_value"); !st.Ok() || got != "123" {
		t.Fatalf("GetStringE: got %q, status %v", got, st)
	}
}

func TestGetEConversionErrors(t *testing.T) {
	v := New()

	v.Set("invalid_bool", "not-a-bool")
	v.Set("invalid_int", "not-an-int")
	v.Set("invalid_float", "not-a-float")

	tests := []struct {
		name string
		run  func() status.Status
	}{
		{
			name: "bool",
			run: func() status.Status {
				_, st := v.GetBoolE("invalid_bool")
				return st
			},
		},
		{
			name: "int",
			run: func() status.Status {
				_, st := v.GetIntE("invalid_int")
				return st
			},
		},
		{
			name: "float64",
			run: func() status.Status {
				_, st := v.GetFloat64E("invalid_float")
				return st
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			st := tt.run()
			if st.Ok() {
				t.Fatal("expected conversion error, got OK status")
			}
			if st.Code() != status.StatusCodeInvalidArgument {
				t.Fatalf("got status code %v, want InvalidArgument", st.Code())
			}
		})
	}
}

func TestGetEMissingKeys(t *testing.T) {
	v := New()

	tests := []struct {
		name string
		run  func() status.Status
	}{
		{
			name: "string",
			run: func() status.Status {
				_, st := v.GetStringE("missing")
				return st
			},
		},
		{
			name: "bool",
			run: func() status.Status {
				_, st := v.GetBoolE("missing")
				return st
			},
		},
		{
			name: "int",
			run: func() status.Status {
				_, st := v.GetIntE("missing")
				return st
			},
		},
		{
			name: "float64",
			run: func() status.Status {
				_, st := v.GetFloat64E("missing")
				return st
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			st := tt.run()
			if st.Ok() {
				t.Fatal("expected missing-key error, got OK status")
			}
			if st.Code() != status.StatusCodeNotFound {
				t.Fatalf("got status code %v, want NotFound", st.Code())
			}
		})
	}
}
