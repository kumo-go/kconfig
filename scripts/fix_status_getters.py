
#!/usr/bin/env python3
"""Fix package-level strict getter wrappers and migrate Engine test calls."""

from pathlib import Path
import re
import subprocess
import sys

ROOT = Path.cwd()
GETTER = ROOT / "engine" / "getter.go"
HELPERS = ROOT / "engine" / "status_getter_test_helpers_test.go"

METHODS = {
    "GetString": "string",
    "GetBool": "bool",
    "GetInt": "int",
    "GetFloat64": "float64",
}


def fail(message):
    print(f"ERROR: {message}", file=sys.stderr)
    raise SystemExit(1)


def replace_call(source, start):
    """Return the end offset of a balanced Go call."""
    opening = source.find("(", start)
    if opening < 0:
        fail("Malformed getter call")

    depth = 0
    quote = None
    escaped = False

    for i in range(opening, len(source)):
        ch = source[i]

        if quote:
            if escaped:
                escaped = False
            elif ch == "\\":
                escaped = True
            elif ch == quote:
                quote = None
            continue

        if ch in ('"', "'", "`"):
            quote = ch
        elif ch == "(":
            depth += 1
        elif ch == ")":
            depth -= 1
            if depth == 0:
                return i + 1

    fail("Unbalanced getter call")


def testing_var(source, offset):
    declarations = list(re.finditer(
        r"func\s+(?:\([^)]*\)\s*)?\w+\s*\((\w+)\s+\*testing\.(?:T|B)\b",
        source[:offset],
    ))
    if not declarations:
        return None

    match = declarations[-1]
    return match.group(1)


def migrate_test_file(path):
    source = path.read_text(encoding="utf-8")
    pattern = re.compile(
        r"\b([A-Za-z_]\w*)\.(GetString|GetBool|GetInt|GetFloat64)\s*\("
    )

    matches = list(pattern.finditer(source))
    if not matches:
        return 0

    replacements = []
    for match in matches:
        receiver, method = match.group(1), match.group(2)
        end = replace_call(source, match.start())
        argument = source[match.end():end - 1]

        tb = testing_var(source, match.start())
        if not tb:
            fail(
                f"{path.relative_to(ROOT)}: cannot determine testing.TB "
                f"for {method} call at offset {match.start()}"
            )

        replacement = f"must{method}({tb}, {receiver}, {argument})"
        replacements.append((match.start(), end, replacement))

    for start, end, replacement in reversed(replacements):
        source = source[:start] + replacement + source[end:]

    path.write_text(source, encoding="utf-8")
    print(f"Migrated {len(replacements)} calls in {path.relative_to(ROOT)}")
    return len(replacements)


def update_package_wrappers():
    source = GETTER.read_text(encoding="utf-8")

    if '"github.com/kumo-go/status"' not in source:
        source = source.replace(
            "import (\n",
            'import (\n\t"github.com/kumo-go/status"\n',
            1,
        )

    for method, typ in METHODS.items():
        pattern = re.compile(
            rf"func {method}\(key string\) {re.escape(typ)} "
            rf"\{{ return v\.{method}\(key\) \}}"
        )
        replacement = (
            f"func {method}(key string) ({typ}, status.Status) "
            f"{{ return v.{method}(key) }}"
        )
        source, count = pattern.subn(replacement, source)

        if count != 1:
            fail(f"getter.go: expected one package wrapper for {method}, found {count}")

    GETTER.write_text(source, encoding="utf-8")
    print("Updated package-level getter wrappers.")


def write_helpers():
    source = '''package engine

import "testing"

func mustGetString(tb testing.TB, v *Engine, key string) string {
    tb.Helper()
    value, st := v.GetString(key)
    if !st.Ok() {
        tb.Fatalf("GetString(%q): %v", key, st)
    }
    return value
}

func mustGetBool(tb testing.TB, v *Engine, key string) bool {
    tb.Helper()
    value, st := v.GetBool(key)
    if !st.Ok() {
        tb.Fatalf("GetBool(%q): %v", key, st)
    }
    return value
}

func mustGetInt(tb testing.TB, v *Engine, key string) int {
    tb.Helper()
    value, st := v.GetInt(key)
    if !st.Ok() {
        tb.Fatalf("GetInt(%q): %v", key, st)
    }
    return value
}

func mustGetFloat64(tb testing.TB, v *Engine, key string) float64 {
    tb.Helper()
    value, st := v.GetFloat64(key)
    if !st.Ok() {
        tb.Fatalf("GetFloat64(%q): %v", key, st)
    }
    return value
}
'''
    if not HELPERS.exists():
        HELPERS.write_text(source, encoding="utf-8")


def main():
    if not (ROOT / "go.mod").is_file():
        fail("Run this script from the repository root.")

    if not GETTER.is_file():
        fail("engine/getter.go not found.")

    update_package_wrappers()

    total = 0
    for path in sorted((ROOT / "engine").rglob("*_test.go")):
        if path == HELPERS:
            continue
        total += migrate_test_file(path)

    write_helpers()

    files = [
        str(GETTER.relative_to(ROOT)),
        str(HELPERS.relative_to(ROOT)),
    ]
    files += [
        str(p.relative_to(ROOT))
        for p in (ROOT / "engine").rglob("*_test.go")
    ]

    subprocess.run(["gofmt", "-w", *files], cwd=ROOT, check=True)

    print(f"\nMigrated {total} test getter calls.")
    print("\nRunning engine tests...")
    result = subprocess.run(["go", "test", "./engine"], cwd=ROOT)
    if result.returncode:
        fail("Engine tests failed.")

    print("\nRunning all tests...")
    result = subprocess.run(["go", "test", "./..."], cwd=ROOT)
    if result.returncode:
        fail("Repository tests failed.")

    print("\nStatus getter migration checks passed.")


if __name__ == "__main__":
    main()
