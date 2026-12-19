package kconfig

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kumo-go/kconfig/engine"
)

func TestEngineConfigObserveValidFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("server:\n  host: localhost\n"), 0644); err != nil {
		t.Fatalf("write config file: %v", err)
	}

	cfg := newEngineConfig(engine.New(), "test")
	requireOK(t, cfg.Observe(path))
}

func TestEngineConfigObserveMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.yaml")

	cfg := newEngineConfig(engine.New(), "test")
	st := cfg.Observe(path)

	if st.Ok() {
		t.Fatal("expected observing a missing file to return an error")
	}
}
