
from pathlib import Path
import re
import subprocess
import sys

root = Path.cwd()
source_path = root / "viper_config.go"

if not source_path.exists():
    sys.exit("Run from the kconfig repository root.")

source = source_path.read_text()


def find_method(text, receiver, method):
    pattern = (
        r"func\s+\(" + re.escape(receiver) + r"\)\s+" +
        re.escape(method) + r"\s*\("
    )
    match = re.search(pattern, text)
    if not match:
        raise RuntimeError(f"Cannot find method {receiver}.{method}")

    brace = text.find("{", match.end())
    if brace < 0:
        raise RuntimeError(f"Cannot find body of {receiver}.{method}")

    depth = 0
    for i in range(brace, len(text)):
        if text[i] == "{":
            depth += 1
        elif text[i] == "}":
            depth -= 1
            if depth == 0:
                return match.start(), brace, i + 1

    raise RuntimeError(f"Unclosed method {receiver}.{method}")


def modify_method(text, receiver, method, transform):
    start, brace, end = find_method(text, receiver, method)
    body = text[brace + 1:end - 1]
    updated = transform(body)
    return text[:brace + 1] + updated + text[end - 1:]


# 1. Return detached values from GetRaw, preserving existing status behavior.
for receiver in ("c *viperConfig", "c *viperConfigView"):
    source = modify_method(
        source,
        receiver,
        "GetRaw",
        lambda body: body.replace(
            "c.v.Get(key)",
            "cloneConfigValue(c.v.Get(key))",
        ),
    )

# 2. Deep-copy named maps and slices while preserving their concrete types.
clone_pattern = re.compile(
    r"func cloneConfigValue\(value any\) any\s*\{.*?\n\}",
    re.S,
)

clone_impl = r'''
func cloneConfigValue(value any) any {
    if value == nil {
        return nil
    }
    return cloneReflectValue(reflect.ValueOf(value)).Interface()
}

func cloneReflectValue(value reflect.Value) reflect.Value {
    switch value.Kind() {
    case reflect.Interface:
        if value.IsNil() {
            return reflect.Zero(value.Type())
        }
        result := reflect.New(value.Type()).Elem()
        result.Set(cloneReflectValue(value.Elem()))
        return result

    case reflect.Map:
        if value.IsNil() {
            return reflect.Zero(value.Type())
        }
        result := reflect.MakeMapWithSize(value.Type(), value.Len())
        iter := value.MapRange()
        for iter.Next() {
            result.SetMapIndex(iter.Key(), cloneReflectValue(iter.Value()))
        }
        return result

    case reflect.Slice:
        if value.IsNil() {
            return reflect.Zero(value.Type())
        }
        result := reflect.MakeSlice(value.Type(), value.Len(), value.Len())
        for i := 0; i < value.Len(); i++ {
            result.Index(i).Set(cloneReflectValue(value.Index(i)))
        }
        return result

    case reflect.Array:
        result := reflect.New(value.Type()).Elem()
        for i := 0; i < value.Len(); i++ {
            result.Index(i).Set(cloneReflectValue(value.Index(i)))
        }
        return result

    default:
        return value
    }
}
'''

source, count = clone_pattern.subn(clone_impl.strip(), source, count=1)
if count != 1:
    raise RuntimeError("Cannot uniquely locate cloneConfigValue.")

# 3. Observe must reject a missing or inaccessible file.
def add_observe_validation(body):
    if "os.Stat(path)" in body:
        return body

    validation = '''
    if _, err := os.Stat(path); err != nil {
        return status.InternalErrorf("observe configuration file: %v", err)
    }
'''
    return validation + body

source = modify_method(
    source,
    "c *viperConfig",
    "Observe",
    add_observe_validation,
)

# Ensure required imports.
def add_import(text, package):
    if re.search(r'"' + re.escape(package) + r'"', text):
        return text

    block = re.search(r'import\s*\((.*?)\)', text, re.S)
    if block:
        pos = block.end(1)
        return text[:pos] + f'\n\t"{package}"' + text[pos:]

    single = re.search(r'import\s+"([^"]+)"', text)
    if single:
        return text.replace(
            single.group(0),
            f'import (\n\t"{single.group(1)}"\n\t"{package}"\n)',
            1,
        )

    raise RuntimeError(f"Cannot add import {package}")

source = add_import(source, "os")
source = add_import(source, "reflect")

# 4. Fix imports in the newly created tests.
test_files = [
    "viper_config_raw_test.go",
    "viper_config_concurrency_test.go",
]

for filename in test_files:
    path = root / filename
    if not path.exists():
        raise RuntimeError(f"Missing expected test file: {filename}")

    content = path.read_text()
    content = content.replace(
        '"github.com/spf13/viper"',
        '"github.com/kumo-go/kconfig/viper"',
    )
    path.write_text(content)

source_path.write_text(source)

print("Updated GetRaw isolation.")
print("Updated cloneConfigValue for named maps and slices.")
print("Updated Observe file validation.")
print("Fixed Engine test imports.")

files = [
    "viper_config.go",
    *test_files,
    "viper_config_clone_types_test.go",
    "viper_config_observe_test.go",
    "viper_config_error_test.go",
]

subprocess.run(["gofmt", "-w", *files], cwd=root, check=True)

print("\nRunning full test suite...")
result = subprocess.run(
    ["go", "test", "-timeout", "60s", "./..."],
    cwd=root,
)
sys.exit(result.returncode)
