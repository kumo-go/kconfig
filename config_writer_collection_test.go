package kconfig

import (
	"reflect"
	"testing"

	"github.com/kumo-go/status"
)

func TestConfigWriterSetCollections(t *testing.T) {
	core := NewEngineConfig("writer")
	writer := core.Writer()
	view := core.View()

	if st := writer.SetRawSlice("raw", []any{"a", 1}); !st.Ok() {
		t.Fatal(st)
	}
	if st := writer.SetBoolSlice("bools", []bool{true, false}); !st.Ok() {
		t.Fatal(st)
	}
	if st := writer.SetIntSlice("ints", []int{1, 2}); !st.Ok() {
		t.Fatal(st)
	}
	if st := writer.SetFloatSlice("floats", []float64{1.5, 2.5}); !st.Ok() {
		t.Fatal(st)
	}
	if st := writer.SetStringSlice("strings", []string{"a", "b"}); !st.Ok() {
		t.Fatal(st)
	}
	if st := writer.SetMap("server", map[string]any{"host": "localhost"}); !st.Ok() {
		t.Fatal(st)
	}

	raw, st := view.GetRawSlice("raw")
	requireWriterStatusOK(t, st)
	if !reflect.DeepEqual(raw, []any{"a", 1}) {
		t.Fatalf("raw = %#v", raw)
	}

	bools, st := view.GetBoolSlice("bools")
	requireWriterStatusOK(t, st)
	if !reflect.DeepEqual(bools, []bool{true, false}) {
		t.Fatalf("bools = %#v", bools)
	}

	ints, st := view.GetIntSlice("ints")
	requireWriterStatusOK(t, st)
	if !reflect.DeepEqual(ints, []int{1, 2}) {
		t.Fatalf("ints = %#v", ints)
	}

	floats, st := view.GetFloatSlice("floats")
	requireWriterStatusOK(t, st)
	if !reflect.DeepEqual(floats, []float64{1.5, 2.5}) {
		t.Fatalf("floats = %#v", floats)
	}

	strings, st := view.GetStringSlice("strings")
	requireWriterStatusOK(t, st)
	if !reflect.DeepEqual(strings, []string{"a", "b"}) {
		t.Fatalf("strings = %#v", strings)
	}

	server, st := view.GetMap("server")
	requireWriterStatusOK(t, st)
	if !reflect.DeepEqual(server, map[string]any{"host": "localhost"}) {
		t.Fatalf("server = %#v", server)
	}

	if st := writer.SetIntSlice("strings", []int{9}); !st.Ok() {
		t.Fatal(st)
	}
	replaced, st := view.GetIntSlice("strings")
	requireWriterStatusOK(t, st)
	if !reflect.DeepEqual(replaced, []int{9}) {
		t.Fatalf("replaced = %#v", replaced)
	}

	if st := writer.SetStringSlice("nil", nil); !st.Ok() {
		t.Fatal(st)
	}
	nilSlice, st := view.GetRaw("nil")
	requireWriterStatusOK(t, st)
	if nilSlice == nil || !reflect.ValueOf(nilSlice).IsNil() {
		t.Fatalf("nil slice = %#v", nilSlice)
	}

	if st := writer.SetMap("nilmap", nil); !st.Ok() {
		t.Fatal(st)
	}
}

func TestConfigWriterSetCollectionIfNotExists(t *testing.T) {
	core := NewEngineConfig("writer")
	writer := core.Writer()

	if st := writer.SetIntSliceIfNotExists("ints", []int{1}); !st.Ok() {
		t.Fatal(st)
	}
	st := writer.SetIntSliceIfNotExists("ints", []int{2})
	if st.Code() != status.StatusCodeAlreadyExists {
		t.Fatalf("status = %v", st)
	}
	got, st := core.View().GetIntSlice("ints")
	requireWriterStatusOK(t, st)
	if !reflect.DeepEqual(got, []int{1}) {
		t.Fatalf("ints = %#v", got)
	}

	if st := writer.SetMapIfNotExists("server", map[string]any{"port": 1}); !st.Ok() {
		t.Fatal(st)
	}
	st = writer.SetMapIfNotExists("server", map[string]any{"port": 2})
	if st.Code() != status.StatusCodeAlreadyExists {
		t.Fatalf("map status = %v", st)
	}

	if st := writer.SetRawSliceIfNotExists("raw", []any{1}); !st.Ok() {
		t.Fatal(st)
	}
	if st := writer.SetBoolSliceIfNotExists("bools", []bool{true}); !st.Ok() {
		t.Fatal(st)
	}
	if st := writer.SetFloatSliceIfNotExists("floats", []float64{1.5}); !st.Ok() {
		t.Fatal(st)
	}
	if st := writer.SetStringSliceIfNotExists("strings", []string{"a"}); !st.Ok() {
		t.Fatal(st)
	}
}

func TestConfigWriterSetCollectionIfExists(t *testing.T) {
	core := NewEngineConfig("writer")
	writer := core.Writer()

	st := writer.SetIntSliceIfExists("ints", []int{1})
	if st.Code() != status.StatusCodeNotFound {
		t.Fatalf("missing status = %v", st)
	}
	if core.View().Exists("ints") {
		t.Fatal("missing key was written")
	}

	if st := writer.SetString("name", "old"); !st.Ok() {
		t.Fatal(st)
	}
	if st := writer.SetStringSliceIfExists("name", []string{"new"}); !st.Ok() {
		t.Fatal(st)
	}
	got, st := core.View().GetStringSlice("name")
	requireWriterStatusOK(t, st)
	if !reflect.DeepEqual(got, []string{"new"}) {
		t.Fatalf("name = %#v", got)
	}

	if st := writer.SetMap("server", map[string]any{"port": 1}); !st.Ok() {
		t.Fatal(st)
	}
	if st := writer.SetMapIfExists("server", map[string]any{"port": 2}); !st.Ok() {
		t.Fatal(st)
	}
	server, st := core.View().GetMap("server")
	requireWriterStatusOK(t, st)
	if !reflect.DeepEqual(server, map[string]any{"port": 2}) {
		t.Fatalf("server = %#v", server)
	}

	st = writer.SetRawSliceIfExists("missing-raw", []any{1})
	if st.Code() != status.StatusCodeNotFound {
		t.Fatalf("raw status = %v", st)
	}
	st = writer.SetBoolSliceIfExists("missing-bool", []bool{true})
	if st.Code() != status.StatusCodeNotFound {
		t.Fatalf("bool status = %v", st)
	}
	st = writer.SetFloatSliceIfExists("missing-float", []float64{1})
	if st.Code() != status.StatusCodeNotFound {
		t.Fatalf("float status = %v", st)
	}
	st = writer.SetStringSliceIfExists("missing-string", []string{"a"})
	if st.Code() != status.StatusCodeNotFound {
		t.Fatalf("string status = %v", st)
	}
	st = writer.SetMapIfExists("missing-map", map[string]any{})
	if st.Code() != status.StatusCodeNotFound {
		t.Fatalf("map status = %v", st)
	}
}

func requireWriterStatusOK(t *testing.T, st status.Status) {
	t.Helper()
	if !st.Ok() {
		t.Fatal(st)
	}
}
