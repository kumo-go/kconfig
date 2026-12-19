
#!/usr/bin/env python3
"""Unify the strict Engine getter API around status.Status."""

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

CALL_RENAMES = {
    ".GetStringE(": ".GetString(",
    ".GetBoolE(": ".GetBool(",
    ".GetIntE(": ".GetInt(",
    ".GetFloat64E(": ".GetFloat64(",
}


def run(*args: str, check: bool = True) -> subprocess.CompletedProcess:
    return subprocess.run(
        args,
        cwd=ROOT,
        text=True,
        stdout=subprocess.PIPE,
        stderr=subprocess.STDOUT,
        check=check,
    )


def fail(message: str) -> None:
    print(f"ERROR: {message}", file=sys.stderr)
    raise SystemExit(1)


def git_clean_check() -> None:
    result = run("git", "status", "--porcelain")
    if result.stdout.strip():
        fail(
            "Git working tree is not clean. "
            "Commit or stash existing changes before migration."
        )


def replace_exactly_once(source: str, old: str, new: str, label: str) -> str:
    count = source.count(old)
    if count != 1:
        fail(f"{label}: expected exactly one occurrence, found {count}")
    return source.replace(old, new, 1)


def rename_engine_getters() -> None:
    if not STATUS_FILE.is_file():
        fail(f"Missing file: {STATUS_FILE}")

    source = STATUS_FILE.read_text(encoding="utf-8")

    for old, new in RENAMES.items():
        source = replace_exactly_once(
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
    print("Updated engine strict getter names.")


def update_adapter_calls() -> None:
    if not ADAPTER_FILE.is_file():
        fail(f"Missing file: {ADAPTER_FILE}")

    source = ADAPTER_FILE.read_text(encoding="utf-8")
    original = source

    for old, new in CALL_RENAMES.items():
        source = source.replace(old, new)

    if source == original:
        fail("No legacy strict getter calls found in viper_config.go.")

    ADAPTER_FILE.write_text(source, encoding="utf-8")
    print("Updated viperConfig and viperConfigView getter calls.")


def scan_legacy_calls() -> list[str]:
    patterns = [
        re.compile(r"\.GetStringE\s*\("),
        re.compile(r"\.GetBoolE\s*\("),
        re.compile(r"\.GetIntE\s*\("),
        re.compile(r"\.GetFloat64E\s*\("),
    ]

    findings: list[str] = []

    for path in ROOT.rglob("*.go"):
        if any(part in {".git", "vendor"} for part in path.parts):
            continue

        content = path.read_text(encoding="utf-8")
        for number, line in enumerate(content.splitlines(), 1):
            if any(pattern.search(line) for pattern in patterns):
                findings.append(f"{path.relative_to(ROOT)}:{number}: {line.strip()}")

    return findings


def format_go_files() -> None:
    files = [
        str(STATUS_FILE.relative_to(ROOT)),
        str(ADAPTER_FILE.relative_to(ROOT)),
    ]
    run("gofmt", "-w", *files)
    print("gofmt completed.")


def main() -> None:
    if not (ROOT / "go.mod").is_file():
        fail("Run this script from the repository root.")

    git_clean_check()

    rename_engine_getters()
    update_adapter_calls()
    format_go_files()

    remaining = scan_legacy_calls()
    if remaining:
        print("\nLegacy strict getter calls remain:")
        for item in remaining:
            print(f"  {item}")
        fail(
            "Migration is incomplete. Review the remaining call sites "
            "before continuing."
        )

    print("\nRunning tests...")
    result = run("go", "test", "./...", check=False)
    print(result.stdout)

    if result.returncode != 0:
        fail("Tests failed. Review the output above.")

    print("\nGetter API migration completed successfully.")


if __name__ == "__main__":
    main()
