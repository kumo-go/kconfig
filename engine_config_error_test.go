package kconfig

import (
	"testing"

	"github.com/kumo-go/kconfig/engine"
)

func TestEngineConfigGetRawMissingKeyStatus(t *testing.T) {
	cfg := newEngineConfig(engine.New(), "test")

	_, st := cfg.GetRaw("missing")
	if st.Ok() {
		t.Fatal("expected missing key to return an error status")
	}
}

func TestEngineConfigGetIntInvalidValueStatus(t *testing.T) {
	v := engine.New()
	v.Set("server.port", "not-an-integer")

	cfg := newEngineConfig(v, "test")

	_, st := cfg.GetInt("server.port")
	if st.Ok() {
		t.Fatal("expected invalid integer conversion to return an error status")
	}
}

func TestEngineConfigGetBoolInvalidValueStatus(t *testing.T) {
	v := engine.New()
	v.Set("server.enabled", "not-a-boolean")

	cfg := newEngineConfig(v, "test")

	_, st := cfg.GetBool("server.enabled")
	if st.Ok() {
		t.Fatal("expected invalid boolean conversion to return an error status")
	}
}

func TestEngineConfigViewMissingKeyStatus(t *testing.T) {
	cfg := newEngineConfig(engine.New(), "test")

	_, st := cfg.View().GetRaw("missing")
	if st.Ok() {
		t.Fatal("expected missing key to return an error status")
	}
}
