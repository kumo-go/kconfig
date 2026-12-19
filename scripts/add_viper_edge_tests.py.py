
from pathlib import Path
import subprocess
import sys

root = Path.cwd()

if not (root / "go.mod").is_file() or not (root / "viper_config.go").is_file():
    sys.exit("Run this script from the kconfig repository root.")

tests = {
    "viper_config_raw_test.go": r'''
package kconfig

import (
    "testing"

    "github.com/spf13/viper"
)

func TestViperConfigGetRawNestedValuesIndependent(t *testing.T) {
    v := viper.New()
    v.Set("options", map[string]any{
        "name": "original",
        "nested": map[string]any{
            "value": "original",
        },
        "items": []any{
            "original",
            map[string]any{"value": "original"},
        },
    })

    cfg := newViperConfig(v, "test")

    raw, st := cfg.GetRaw("options")
    if !st.Ok() {
        t.Fatalf("GetRaw failed: %v", st)
    }

    options, ok := raw.(map[string]any)
    if !ok {
        t.Fatalf("expected map[string]any, got %T", raw)
    }

    options["name"] = "changed"
    options["nested"].(map[string]any)["value"] = "changed"
    options["items"].([]any)[0] = "changed"
    options["items"].([]any)[1].(map[string]any)["value"] = "changed"

    second, st := cfg.GetRaw("options")
    if !st.Ok() {
        t.Fatalf("second GetRaw failed: %v", st)
    }

    current := second.(map[string]any)
    if got := current["name"]; got != "original" {
        t.Fatalf("stored name was modified through GetRaw: %v", got)
    }
    if got := current["nested"].(map[string]any)["value"]; got != "original" {
        t.Fatalf("stored nested value was modified through GetRaw: %v", got)
    }
    if got := current["items"].([]any)[0]; got != "original" {
        t.Fatalf("stored slice value was modified through GetRaw: %v", got)
    }
    if got := current["items"].([]any)[1].(map[string]any)["value"]; got != "original" {
        t.Fatalf("stored nested slice value was modified through GetRaw: %v", got)
    }
}

func TestViperConfigViewGetRawNestedValuesIndependent(t *testing.T) {
    v := viper.New()
    v.Set("options", map[string]any{
        "nested": map[string]any{"value": "original"},
        "items": []any{"original"},
    })

    cfg := newViperConfig(v, "test")

    raw, st := cfg.View().GetRaw("options")
    if !st.Ok() {
        t.Fatalf("View.GetRaw failed: %v", st)
    }

    options := raw.(map[string]any)
    options["nested"].(map[string]any)["value"] = "changed"
    options["items"].([]any)[0] = "changed"

    second, st := cfg.GetRaw("options")
    if !st.Ok() {
        t.Fatalf("GetRaw failed: %v", st)
    }

    current := second.(map[string]any)
    if got := current["nested"].(map[string]any)["value"]; got != "original" {
        t.Fatalf("stored nested value was modified through View.GetRaw: %v", got)
    }
    if got := current["items"].([]any)[0]; got != "original" {
        t.Fatalf("stored slice value was modified through View.GetRaw: %v", got)
    }
}
''',

    "viper_config_clone_types_test.go": r'''
package kconfig

import "testing"

type cloneTestMap map[string]any
type cloneTestSlice []any

func TestCloneConfigValueNamedMap(t *testing.T) {
    original := cloneTestMap{
        "name": "original",
        "nested": map[string]any{
            "value": "original",
        },
    }

    cloned, ok := cloneConfigValue(original).(cloneTestMap)
    if !ok {
        t.Fatalf("expected cloneTestMap, got %T", cloneConfigValue(original))
    }

    cloned["name"] = "changed"
    cloned["nested"].(map[string]any)["value"] = "changed"

    if got := original["name"]; got != "original" {
        t.Fatalf("original map was modified: %v", got)
    }
    if got := original["nested"].(map[string]any)["value"]; got != "original" {
        t.Fatalf("original nested map was modified: %v", got)
    }
}

func TestCloneConfigValueNamedSlice(t *testing.T) {
    original := cloneTestSlice{
        "original",
        map[string]any{"value": "original"},
    }

    cloned, ok := cloneConfigValue(original).(cloneTestSlice)
    if !ok {
        t.Fatalf("expected cloneTestSlice, got %T", cloneConfigValue(original))
    }

    cloned[0] = "changed"
    cloned[1].(map[string]any)["value"] = "changed"

    if got := original[0]; got != "original" {
        t.Fatalf("original slice was modified: %v", got)
    }
    if got := original[1].(map[string]any)["value"]; got != "original" {
        t.Fatalf("original nested map was modified: %v", got)
    }
}
''',

    "viper_config_observe_test.go": r'''
package kconfig

import (
    "os"
    "path/filepath"
    "testing"
)

func TestViperConfigObserveValidFile(t *testing.T) {
    path := filepath.Join(t.TempDir(), "config.yaml")
    if err := os.WriteFile(path, []byte("server:\n  host: localhost\n"), 0644); err != nil {
        t.Fatalf("write config file: %v", err)
    }

    cfg := newViperConfigFromTest()
    requireOK(t, cfg.Observe(path))
}

func TestViperConfigObserveMissingFile(t *testing.T) {
    path := filepath.Join(t.TempDir(), "missing.yaml")

    cfg := newViperConfigFromTest()
    st := cfg.Observe(path)

    if st.Ok() {
        t.Fatal("expected observing a missing file to return an error")
    }
}
''',

    "viper_config_concurrency_test.go": r'''
package kconfig

import (
    "fmt"
    "sync"
    "testing"

    "github.com/spf13/viper"
)

func TestViperConfigConcurrentReadOnlyAccess(t *testing.T) {
    v := viper.New()
    v.Set("server.host", "localhost")
    v.Set("server.port", 8080)
    v.Set("server.enabled", true)

    cfg := newViperConfig(v, "test")

    const workers = 16
    const iterations = 100

    var wg sync.WaitGroup
    errors := make(chan string, workers*iterations)

    for worker := 0; worker < workers; worker++ {
        wg.Add(1)
        go func() {
            defer wg.Done()

            for i := 0; i < iterations; i++ {
                host, st := cfg.GetString("server.host")
                if !st.Ok() || host != "localhost" {
                    errors <- fmt.Sprintf("GetString: value=%q status=%v", host, st)
                }

                port, st := cfg.GetInt("server.port")
                if !st.Ok() || port != 8080 {
                    errors <- fmt.Sprintf("GetInt: value=%d status=%v", port, st)
                }

                enabled, st := cfg.GetBool("server.enabled")
                if !st.Ok() || !enabled {
                    errors <- fmt.Sprintf("GetBool: value=%v status=%v", enabled, st)
                }

                if !cfg.Exists("server.host") {
                    errors <- "Exists returned false for server.host"
                }
            }
        }()
    }

    wg.Wait()
    close(errors)

    for err := range errors {
        t.Error(err)
    }
}
''',

    "viper_config_error_test.go": r'''
package kconfig

import (
    "testing"

    "github.com/spf13/viper"
)

func TestViperConfigGetRawMissingKeyStatus(t *testing.T) {
    cfg := newViperConfig(viper.New(), "test")

    _, st := cfg.GetRaw("missing")
    if st.Ok() {
        t.Fatal("expected missing key to return an error status")
    }
}

func TestViperConfigGetIntInvalidValueStatus(t *testing.T) {
    v := viper.New()
    v.Set("server.port", "not-an-integer")

    cfg := newViperConfig(v, "test")

    _, st := cfg.GetInt("server.port")
    if st.Ok() {
        t.Fatal("expected invalid integer conversion to return an error status")
    }
}

func TestViperConfigGetBoolInvalidValueStatus(t *testing.T) {
    v := viper.New()
    v.Set("server.enabled", "not-a-boolean")

    cfg := newViperConfig(v, "test")

    _, st := cfg.GetBool("server.enabled")
    if st.Ok() {
        t.Fatal("expected invalid boolean conversion to return an error status")
    }
}

func TestViperConfigViewMissingKeyStatus(t *testing.T) {
    cfg := newViperConfig(viper.New(), "test")

    _, st := cfg.View().GetRaw("missing")
    if st.Ok() {
        t.Fatal("expected missing key to return an error status")
    }
}
'''
}

# Validate dependencies on existing constructors and test helpers.
source = (root / "viper_config.go").read_text()
if "newViperConfig(" not in source:
    sys.exit("Cannot find newViperConfig; no files written.")

# Avoid overwriting existing test files.
existing = [name for name in tests if (root / name).exists()]
if existing:
    sys.exit("Refusing to overwrite existing files: " + ", ".join(existing))

# The current test helper creates an empty Engine config.
# Keep this helper local to the Observe test file.
observe_path = root / "viper_config_observe_test.go"
tests["viper_config_observe_test.go"] = tests["viper_config_observe_test.go"].replace(
    "newViperConfigFromTest()",
    "newViperConfig(viper.New(), \"test\")",
).replace(
    '"testing"\n',
    '"testing"\n\n    "github.com/spf13/viper"\n',
)

for name, content in tests.items():
    (root / name).write_text(content.strip() + "\n")
    print(f"Created {name}")

print("\nFormatting new test files...")
subprocess.run(
    ["gofmt", "-w", *tests.keys()],
    cwd=root,
    check=True,
)

print("\nRunning focused tests...")
focused = subprocess.run(
    ["go", "test", "-timeout", "60s", "."],
    cwd=root,
)
if focused.returncode:
    print("\nFocused tests failed. Review failures before proceeding.")
    sys.exit(focused.returncode)

print("\nRunning race detector on the read-only concurrency test...")
race = subprocess.run(
    ["go", "test", "-race", "-run", "^TestViperConfigConcurrentReadOnlyAccess$", "."],
    cwd=root,
)
if race.returncode:
    sys.exit(race.returncode)

print("\nRunning full test suite...")
full = subprocess.run(
    ["go", "test", "-timeout", "60s", "./..."],
    cwd=root,
)
sys.exit(full.returncode)
