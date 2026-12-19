
#!/usr/bin/env python3
"""Rename strict Engine getters to the unified status.Status API."""

from __future__ import annotations

import re
import subprocess
import sys
from pathlib import Path

ROOT = Path.cwd()
ENGINE = ROOT / "engine"
STATUS_FILE = ENGINE / "get_status.go"
ADAPTER_FILE = ROOT / "viper_config.go"

RENAMES = {
    "GetStringE": "GetString",
    "GetBoolE": "GetBool",
    "GetIntE": "GetInt",
    "GetFloat64E": "GetFloat64",
}

def fail(message: str) -> None:
    print(f"ERROR: {message}", file=sys.stderr)
    raise SystemExit(1)


def run(*args: str, check: bool = True) -> subprocess.CompletedProcess:
    return subprocess.run(
        args,
        cwd=ROOT,
        text=True,
        stdout=subprocess.PIPE,
        stderr=subprocess.STDOUT,
        check=check,
    )


def replace_once(source: str, old: str, new: str, label: str) -> str:
    count = source.count(old)
    if count != 1:
        fail(f"{label}: expected exactly one occurrence, found {count}")
    return source.replace(old, new, 1)


def rename_engine_getters() -> None:
    if not STATUS_FILE.is_file():
        fail(f"Missing file: {STATUS_FILE}")

    source = STATUS_FILE.read_text(encoding="utf-8")

    for old, new in RENAMES.items():
        source = replace_once(
            source,
            f"func (v *Engine) {old}(",
            f"func (v *Engine) {new}(",
            f"Engine.{old}",
        )
        source = source.replace(
            f"// {old} returns",
            f"// {new} returns",
        )

    STATUS_FILE.write_text(source, encoding="utf-8")
    print("Renamed strict Engine getters.")


def update_calls() -> None:
    changed = []

    for path in ROOT.rglob("*.go"):
        if any(part in {".git", "vendor"} for part in path.parts):
            continue

        source = path.read_text(encoding="utf-8")
        updated = source

        for old, new in RENAMES.items():
            updated = updated.replace(f".{old}(", f".{new}(")

        if updated != source:
            path.write_text(updated, encoding="utf-8")
            changed.append(path.relative_to(ROOT))

    print(f"Updated getter calls in {len(changed)} Go files.")
    for path in changed:
        print(f"  {path}")


def scan_legacy_calls() -> list[str]:
    pattern = re.compile(
        r"\b(?:GetStringE|GetBoolE|GetIntE|GetFloat64E)\s*\("
    )
    findings = []

    for path in ROOT.rglob("*.go"):
        if any(part in {".git", "vendor"} for part in path.parts):
            continue

        for number, line in enumerate(
            path.read_text(encoding="utf-8").splitlines(), 1
        ):
            if pattern.search(line):
                findings.append(
                    f"{path.relative_to(ROOT)}:{number}: {line.strip()}"
                )

    return findings


def format_go_files() -> None:
    files = [
        str(path.relative_to(ROOT))
        for path in ROOT.rglob("*.go")
        if not any(part in {".git", "vendor"} for part in path.parts)
    ]

    if files:
        run("gofmt", "-w", *files)

    print("gofmt completed.")


def main() -> None:
    if not (ROOT / "go.mod").is_file():
        fail("Run this script from the repository root.")

    rename_engine_getters()
    update_calls()
    format_go_files()

    remaining = scan_legacy_calls()
    if remaining:
        print("\nLegacy strict getter references remain:")
        for item in remaining:
            print(f"  {item}")
        fail("Legacy getter references remain.")

    print("\nRunning tests...")
    result = run("go", "test", "./...", check=False)
    print(result.stdout)

    if result.returncode:
        fail("Tests failed.")

    print("\nStrict getter rename completed successfully.")


if __name__ == "__main__":
    main()
