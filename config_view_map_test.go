package kconfig

import (
	"reflect"
	"testing"

	"github.com/kumo-go/kconfig/identity"
	"github.com/kumo-go/status"
)

func TestConfigViewGetMap(t *testing.T) {
	core := NewEngineConfig("map")
	core.SetRaw("server", map[string]any{
		"host": "localhost",
		"port": 8080,
	})
	core.SetRaw("empty", map[string]any{})
	core.SetRaw("bad", []any{1})

	view := core.View()

	got, st := view.GetMap("server")
	if !st.Ok() {
		t.Fatal(st)
	}
	if !reflect.DeepEqual(got, map[string]any{"host": "localhost", "port": 8080}) {
		t.Fatalf("server = %#v", got)
	}

	empty, st := view.GetMap("empty")
	if !st.Ok() {
		t.Fatal(st)
	}
	if len(empty) != 0 {
		t.Fatalf("empty = %#v", empty)
	}

	_, st = view.GetMap("missing")
	if st.Code() != status.StatusCodeNotFound {
		t.Fatalf("missing status = %v", st)
	}

	_, st = view.GetMap("bad")
	if st.Code() != status.StatusCodeInvalidArgument {
		t.Fatalf("bad status = %v", st)
	}

	fallback := map[string]any{"host": "default"}
	if got := view.GetMapOrDefault("missing", fallback); !reflect.DeepEqual(got, fallback) {
		t.Fatalf("default = %#v", got)
	}
	if got := view.GetMapOrDefault("server", fallback); got["port"] != 8080 {
		t.Fatalf("default hit = %#v", got)
	}

	if got := view.GetMapOrDie("server"); got["host"] != "localhost" {
		t.Fatalf("or die = %#v", got)
	}

	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	view.GetMapOrDie("missing")
}

func TestConfigViewGetMapFromYAML(t *testing.T) {
	core := NewEngineConfig("map")
	st := core.LoadString(`
server:
  host: localhost
  port: 8080
`, identity.YamlType)
	if !st.Ok() {
		t.Fatal(st)
	}

	got, st := core.View().GetMap("server")
	if !st.Ok() {
		t.Fatal(st)
	}
	if got["host"] != "localhost" {
		t.Fatalf("host = %#v", got["host"])
	}
	port, st := core.View().GetInt("server.port")
	if !st.Ok() || port != 8080 {
		t.Fatalf("port = %d, status %v", port, st)
	}
}
