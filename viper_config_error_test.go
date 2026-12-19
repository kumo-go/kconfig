package kconfig

import (
	"testing"

	"github.com/kumo-go/kconfig/engine"
)

func TestViperConfigGetRawMissingKeyStatus(t *testing.T) {
	cfg := newViperConfig(engine.New(), "test")

	_, st := cfg.GetRaw("missing")
	if st.Ok() {
		t.Fatal("expected missing key to return an error status")
	}
}

func TestViperConfigGetIntInvalidValueStatus(t *testing.T) {
	v := engine.New()
	v.Set("server.port", "not-an-integer")

	cfg := newViperConfig(v, "test")

	_, st := cfg.GetInt("server.port")
	if st.Ok() {
		t.Fatal("expected invalid integer conversion to return an error status")
	}
}

func TestViperConfigGetBoolInvalidValueStatus(t *testing.T) {
	v := engine.New()
	v.Set("server.enabled", "not-a-boolean")

	cfg := newViperConfig(v, "test")

	_, st := cfg.GetBool("server.enabled")
	if st.Ok() {
		t.Fatal("expected invalid boolean conversion to return an error status")
	}
}

func TestViperConfigViewMissingKeyStatus(t *testing.T) {
	cfg := newViperConfig(engine.New(), "test")

	_, st := cfg.View().GetRaw("missing")
	if st.Ok() {
		t.Fatal("expected missing key to return an error status")
	}
}
