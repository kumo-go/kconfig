package kconfig

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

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

// TestEngineConfigObserveNotFoundIsTyped verifies the missing-file status
// is a typed NotFound status.
func TestEngineConfigObserveNotFoundIsTyped(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.yaml")

	cfg := newEngineConfig(engine.New(), "test")
	st := cfg.Observe(path)

	if !st.IsNotFoundError() {
		t.Fatalf("expected NotFound status, got: %v", st)
	}
}

// TestEngineConfigFileChangeCallback verifies that registered file-change
// callbacks run after the watched file changed and was reloaded.
func TestEngineConfigFileChangeCallback(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("name: first\n"), 0o644); err != nil {
		t.Fatalf("write config file: %v", err)
	}

	cfg := newEngineConfig(engine.New(), "test")

	var (
		mu      sync.Mutex
		called  int
	)
	cfg.OnFileChange(func() {
		mu.Lock()
		called++
		mu.Unlock()
	})

	requireOK(t, cfg.Observe(path))

	if err := os.WriteFile(path, []byte("name: second\n"), 0o644); err != nil {
		t.Fatalf("rewrite config file: %v", err)
	}

	deadline := time.Now().Add(5 * time.Second)
	for {
		mu.Lock()
		n := called
		mu.Unlock()

		if n >= 1 {
			break
		}

		if time.Now().After(deadline) {
			t.Fatal("file-change callback was not invoked")
		}

		time.Sleep(50 * time.Millisecond)
	}

	// The engine must have reloaded the new content before the callback.
	value, st := cfg.GetString("name")
	if !st.Ok() || value != "second" {
		t.Fatalf("GetString(name) = %q, st = %v; want %q", value, st, "second")
	}
}

// TestEngineConfigUnobserve verifies that callbacks stop after Unobserve.
func TestEngineConfigUnobserve(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("name: first\n"), 0o644); err != nil {
		t.Fatalf("write config file: %v", err)
	}

	cfg := newEngineConfig(engine.New(), "test")

	var (
		mu     sync.Mutex
		called int
	)
	cfg.OnFileChange(func() {
		mu.Lock()
		called++
		mu.Unlock()
	})

	requireOK(t, cfg.Observe(path))

	// Trigger one callback round to prove the watcher is alive.
	if err := os.WriteFile(path, []byte("name: second\n"), 0o644); err != nil {
		t.Fatalf("rewrite config file: %v", err)
	}

	deadline := time.Now().Add(5 * time.Second)
	for {
		mu.Lock()
		n := called
		mu.Unlock()

		if n >= 1 {
			break
		}

		if time.Now().After(deadline) {
			t.Fatal("file-change callback was not invoked before Unobserve")
		}

		time.Sleep(50 * time.Millisecond)
	}

	requireOK(t, cfg.Unobserve())

	// After Unobserve further changes must not invoke callbacks.
	before := func() int {
		mu.Lock()
		defer mu.Unlock()
		return called
	}()

	if err := os.WriteFile(path, []byte("name: third\n"), 0o644); err != nil {
		t.Fatalf("rewrite config file: %v", err)
	}

	time.Sleep(500 * time.Millisecond)

	if after := func() int {
		mu.Lock()
		defer mu.Unlock()
		return called
	}(); after != before {
		t.Fatalf("callback invoked after Unobserve: before = %d, after = %d", before, after)
	}
}

// TestEngineConfigOnFileChangeNil verifies nil callbacks are ignored.
func TestEngineConfigOnFileChangeNil(t *testing.T) {
	cfg := newEngineConfig(engine.New(), "test")

	cfg.OnFileChange(nil) // must not panic
}
