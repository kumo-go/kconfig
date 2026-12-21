package kconfig

import (
	"reflect"
	"testing"

	"github.com/kumo-go/kconfig/identity"
	"github.com/kumo-go/status"
)

func TestConfigViewSliceGetters(t *testing.T) {
	core := NewEngineConfig("slice")
	core.SetRaw("raw", []any{"a", 1})
	core.SetRaw("bools", []any{true, false})
	core.SetRaw("ints", []any{1, 2})
	core.SetRaw("floats", []any{1.5, 2.5})
	core.SetRaw("strings", []any{"a", "b"})
	core.SetRaw("empty", []any{})
	core.SetRaw("bad", map[string]any{"a": 1})

	view := core.View()

	raw, st := view.GetRawSlice("raw")
	requireSliceStatusOK(t, st)
	if !reflect.DeepEqual(raw, []any{"a", 1}) {
		t.Fatalf("raw = %#v", raw)
	}

	bools, st := view.GetBoolSlice("bools")
	requireSliceStatusOK(t, st)
	if !reflect.DeepEqual(bools, []bool{true, false}) {
		t.Fatalf("bools = %#v", bools)
	}

	ints, st := view.GetIntSlice("ints")
	requireSliceStatusOK(t, st)
	if !reflect.DeepEqual(ints, []int{1, 2}) {
		t.Fatalf("ints = %#v", ints)
	}

	floats, st := view.GetFloatSlice("floats")
	requireSliceStatusOK(t, st)
	if !reflect.DeepEqual(floats, []float64{1.5, 2.5}) {
		t.Fatalf("floats = %#v", floats)
	}

	strings, st := view.GetStringSlice("strings")
	requireSliceStatusOK(t, st)
	if !reflect.DeepEqual(strings, []string{"a", "b"}) {
		t.Fatalf("strings = %#v", strings)
	}

	empty, st := view.GetIntSlice("empty")
	requireSliceStatusOK(t, st)
	if len(empty) != 0 {
		t.Fatalf("empty = %#v", empty)
	}

	_, st = view.GetIntSlice("missing")
	if st.Code() != status.StatusCodeNotFound {
		t.Fatalf("missing status = %v", st)
	}

	for _, read := range []func() status.Status{
		func() status.Status { _, st := view.GetRawSlice("bad"); return st },
		func() status.Status { _, st := view.GetBoolSlice("bad"); return st },
		func() status.Status { _, st := view.GetIntSlice("bad"); return st },
		func() status.Status { _, st := view.GetFloatSlice("bad"); return st },
		func() status.Status { _, st := view.GetStringSlice("bad"); return st },
	} {
		st = read()
		if st.Code() != status.StatusCodeInvalidArgument {
			t.Fatalf("bad status = %v", st)
		}
	}
}

func TestConfigViewSliceOrDefault(t *testing.T) {
	core := NewEngineConfig("slice")
	core.SetRaw("ints", []any{1})
	view := core.View()

	got := view.GetIntSliceOrDefault("ints", []int{9})
	if !reflect.DeepEqual(got, []int{1}) {
		t.Fatalf("or default hit = %#v", got)
	}

	fallback := []int{9}
	got = view.GetIntSliceOrDefault("missing", fallback)
	if !reflect.DeepEqual(got, fallback) {
		t.Fatalf("or default miss = %#v", got)
	}

	got = view.GetIntSliceOrDefault("missing", nil)
	if got != nil {
		t.Fatalf("or default nil = %#v", got)
	}

	rawFallback := []any{"x"}
	raw := view.GetRawSliceOrDefault("missing", rawFallback)
	if !reflect.DeepEqual(raw, rawFallback) {
		t.Fatalf("raw default = %#v", raw)
	}

	bools := view.GetBoolSliceOrDefault("missing", []bool{true})
	if !reflect.DeepEqual(bools, []bool{true}) {
		t.Fatalf("bool default = %#v", bools)
	}

	floats := view.GetFloatSliceOrDefault("missing", []float64{1})
	if !reflect.DeepEqual(floats, []float64{1}) {
		t.Fatalf("float default = %#v", floats)
	}

	strings := view.GetStringSliceOrDefault("missing", []string{"x"})
	if !reflect.DeepEqual(strings, []string{"x"}) {
		t.Fatalf("string default = %#v", strings)
	}
}

func TestConfigViewSliceOrDie(t *testing.T) {
	core := NewEngineConfig("slice")
	core.SetRaw("ints", []any{3, 4})
	view := core.View()

	if got := view.GetIntSliceOrDie("ints"); !reflect.DeepEqual(got, []int{3, 4}) {
		t.Fatalf("or die = %#v", got)
	}
	if got := view.GetStringSliceOrDie("ints"); !reflect.DeepEqual(got, []string{"3", "4"}) {
		t.Fatalf("string or die = %#v", got)
	}

	calls := []func(){
		func() { view.GetRawSliceOrDie("missing") },
		func() { view.GetBoolSliceOrDie("missing") },
		func() { view.GetIntSliceOrDie("missing") },
		func() { view.GetFloatSliceOrDie("missing") },
		func() { view.GetStringSliceOrDie("missing") },
	}

	for _, call := range calls {
		func() {
			defer func() {
				if recover() == nil {
					t.Fatal("expected panic")
				}
			}()
			call()
		}()
	}
}

func TestConfigViewSliceFromYAML(t *testing.T) {
	core := NewEngineConfig("slice")
	st := core.LoadString(`
names:
  - kumo
  - go
ports:
  - 80
  - 443
flags:
  - true
  - false
rates:
  - 0.5
  - 1.5
`, identity.YamlType)
	if !st.Ok() {
		t.Fatalf("LoadString: %v", st)
	}

	view := core.View()

	names, st := view.GetStringSlice("names")
	requireSliceStatusOK(t, st)
	if !reflect.DeepEqual(names, []string{"kumo", "go"}) {
		t.Fatalf("names = %#v", names)
	}

	ports, st := view.GetIntSlice("ports")
	requireSliceStatusOK(t, st)
	if !reflect.DeepEqual(ports, []int{80, 443}) {
		t.Fatalf("ports = %#v", ports)
	}

	flags, st := view.GetBoolSlice("flags")
	requireSliceStatusOK(t, st)
	if !reflect.DeepEqual(flags, []bool{true, false}) {
		t.Fatalf("flags = %#v", flags)
	}

	rates, st := view.GetFloatSlice("rates")
	requireSliceStatusOK(t, st)
	if !reflect.DeepEqual(rates, []float64{0.5, 1.5}) {
		t.Fatalf("rates = %#v", rates)
	}

	raw, st := view.GetRawSlice("names")
	requireSliceStatusOK(t, st)
	if !reflect.DeepEqual(raw, []any{"kumo", "go"}) {
		t.Fatalf("raw names = %#v", raw)
	}
}

func requireSliceStatusOK(t *testing.T, st status.Status) {
	t.Helper()
	if !st.Ok() {
		t.Fatal(st)
	}
}
