
from pathlib import Path
import re
import subprocess
import sys

ROOT = Path.cwd()
SOURCE = ROOT / "viper_config.go"
TEST = ROOT / "viper_config_test.go"

if not SOURCE.is_file() or not TEST.is_file():
    sys.exit("Run this script from the kconfig repository root.")

source = SOURCE.read_text()
test = TEST.read_text()


def replace_method(content, receiver, method, body):
    pattern = (
        r"func\s+\(" + re.escape(receiver) +
        r"\)\s+" + re.escape(method) +
        r"\([^)]*\)[^{]*\{.*?\n\}"
    )
    updated, count = re.subn(
        pattern, body.rstrip(), content, count=1, flags=re.S
    )
    if count != 1:
        raise RuntimeError(
            f"Cannot uniquely locate {receiver}.{method}; no changes applied."
        )
    return updated


# 1. Deep-copy View.Clone.
source = replace_method(
    source,
    "c *viperConfigView",
    "Clone",
    """func (c *viperConfigView) Clone() Config {
    v := viper.New()
    if err := v.MergeConfigMap(cloneConfigMap(c.v.AllSettings())); err != nil {
        panic(err)
    }
    return newViperConfig(v, c.name)
}"""
)

# 2. Dump through an independent Engine instance.
source = replace_method(
    source,
    "c *viperConfigView",
    "Dump",
    """func (c *viperConfigView) Dump(path string) status.Status {
    v := viper.New()
    if err := v.MergeConfigMap(cloneConfigMap(c.v.AllSettings())); err != nil {
        return status.InternalErrorf("merge configuration: %v", err)
    }
    return dumpViperConfig(v, path)
}"""
)

tests = {
"TestViperConfigViewCloneNestedValues": r'''
func TestViperConfigViewCloneNestedValues(t *testing.T) {
    v := viper.New()
    v.Set("options", map[string]any{
        "name": "original",
        "nested": map[string]any{"value": "original"},
        "items": []any{
            "original",
            map[string]any{"value": "original"},
        },
    })

    cfg := newViperConfig(v, "test")
    clone := cfg.View().Clone().(*viperConfig)

    cloneOptions := clone.v.Get("options").(map[string]any)
    cloneOptions["name"] = "clone"
    cloneOptions["nested"].(map[string]any)["value"] = "clone"
    cloneOptions["items"].([]any)[0] = "clone"
    cloneOptions["items"].([]any)[1].(map[string]any)["value"] = "clone"

    originalOptions := cfg.v.Get("options").(map[string]any)

    if got := originalOptions["name"]; got != "original" {
        t.Fatalf("original name changed: got %v", got)
    }
    if got := originalOptions["nested"].(map[string]any)["value"]; got != "original" {
        t.Fatalf("original nested value changed: got %v", got)
    }
    if got := originalOptions["items"].([]any)[0]; got != "original" {
        t.Fatalf("original slice value changed: got %v", got)
    }
    if got := originalOptions["items"].([]any)[1].(map[string]any)["value"]; got != "original" {
        t.Fatalf("original nested slice value changed: got %v", got)
    }

    originalOptions["nested"].(map[string]any)["value"] = "updated"
    cloneOptions = clone.v.Get("options").(map[string]any)

    if got := cloneOptions["nested"].(map[string]any)["value"]; got != "clone" {
        t.Fatalf("clone changed after original mutation: got %v", got)
    }
}
''',
"TestViperConfigViewDump": r'''
func TestViperConfigViewDump(t *testing.T) {
    v := viper.New()
    v.Set("server", map[string]any{
        "host": "localhost",
        "port": 8080,
    })

    cfg := newViperConfig(v, "test")
    before := cloneConfigMap(cfg.v.AllSettings())
    path := filepath.Join(t.TempDir(), "config.yaml")

    requireOK(t, cfg.View().Dump(path))

    data, err := os.ReadFile(path)
    if err != nil {
        t.Fatalf("read dumped config: %v", err)
    }

    content := string(data)
    if !strings.Contains(content, "localhost") {
        t.Fatalf("dumped config missing host: %s", content)
    }
    if !strings.Contains(content, "8080") {
        t.Fatalf("dumped config missing port: %s", content)
    }

    after := cfg.v.AllSettings()
    if !reflect.DeepEqual(before, after) {
        t.Fatalf("view dump changed source configuration:\nbefore: %#v\nafter: %#v", before, after)
    }
}
'''
}

# 3. Append only tests that do not already exist.
for name, body in tests.items():
    if re.search(r"\bfunc\s+" + re.escape(name) + r"\s*\(", test):
        print(f"SKIP existing test: {name}")
        continue
    test += "\n" + body.strip() + "\n"
    print(f"ADD test: {name}")

# 4. Ensure test imports.
required_imports = ["os", "path/filepath", "reflect", "strings"]

for package in required_imports:
    if re.search(r'"' + re.escape(package) + r'"', test):
        continue

    import_block = re.search(r"import\s*\((.*?)\)", test, re.S)
    if import_block:
        start, end = import_block.span(1)
        test = test[:start] + import_block.group(1) + f'\n    "{package}"' + test[end:]
    else:
        single_import = re.search(r'import\s+"([^"]+)"', test)
        if single_import:
            old = single_import.group(0)
            test = test.replace(
                old,
                f'import (\n    "{single_import.group(1)}"\n    "{package}"\n)',
                1,
            )
        else:
            raise RuntimeError("Cannot locate test import declaration.")

SOURCE.write_text(source)
TEST.write_text(test)

print("Formatting Go files...")
subprocess.run(["gofmt", "-w", str(SOURCE), str(TEST)], check=True)

print("Running full test suite...")
result = subprocess.run(
    ["go", "test", "-v", "-timeout", "60s", "./..."],
    cwd=ROOT,
)
sys.exit(result.returncode)
