
#!/usr/bin/env python3
"""Remove legacy silent getters superseded by strict status getters."""

from pathlib import Path
import re
import subprocess
import sys

ROOT = Path.cwd()
TARGET = ROOT / "engine" / "getter.go"

METHODS = ("GetString", "GetBool", "GetInt", "GetFloat64")


def fail(message: str) -> None:
    print(f"ERROR: {message}", file=sys.stderr)
    raise SystemExit(1)


def remove_method(source: str, name: str) -> str:
    pattern = re.compile(
        rf"(?m)^func \(v \*Engine\) {name}\([^)]*\)[^\n]*\{{"
    )
    matches = list(pattern.finditer(source))

    if len(matches) != 1:
        fail(f"{name}: expected one Engine method, found {len(matches)}")

    start = matches[0].start()
    brace = source.find("{", matches[0].start())
    depth = 0
    end = None

    for i in range(brace, len(source)):
        if source[i] == "{":
            depth += 1
        elif source[i] == "}":
            depth -= 1
            if depth == 0:
                end = i + 1
                break

    if end is None:
        fail(f"{name}: cannot find method end")

    # Remove the method and its immediately preceding documentation.
    line_start = source.rfind("\n", 0, start) + 1
    previous = source[:line_start]
    doc_start = previous.rfind("\n\n") + 2

    if previous[doc_start:].lstrip().startswith("//"):
        start = doc_start

    return source[:start] + source[end:]


def main() -> None:
    if not (ROOT / "go.mod").is_file():
        fail("Run from repository root.")

    if not TARGET.is_file():
        fail(f"Missing {TARGET}")

    source = TARGET.read_text(encoding="utf-8")

    for method in METHODS:
        source = remove_method(source, method)
        print(f"Removed legacy Engine.{method}.")

    TARGET.write_text(source, encoding="utf-8")

    subprocess.run(
        ["gofmt", "-w", str(TARGET)],
        cwd=ROOT,
        check=True,
    )

    print("\nRunning engine tests...")
    result = subprocess.run(
        ["go", "test", "./engine"],
        cwd=ROOT,
        text=True,
    )

    if result.returncode:
        fail("Engine tests failed.")

    print("\nDuplicate getter implementations removed.")


if __name__ == "__main__":
    main()
