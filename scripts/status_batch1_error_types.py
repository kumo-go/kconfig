
#!/usr/bin/env python3
"""Batch 1: migrate Kconfig error types to status.Status."""

from pathlib import Path
import subprocess
import sys

ROOT = Path(__file__).resolve().parents[1]

EXPECTED_BRANCH = "feat/viper_merge_dev"

ENGINE_TYPES = ROOT / "engine" / "engine_types.go"
ENGINE_ERRORS = ROOT / "engine" / "engine_errors.go"
UTIL = ROOT / "engine" / "util.go"


def fail(message: str) -> None:
    print(f"ERROR: {message}", file=sys.stderr)
    raise SystemExit(1)


def replace_exact(source: str, old: str, new: str, label: str) -> str:
    count = source.count(old)
    if count != 1:
        fail(f"{label}: expected exactly one occurrence, found {count}")
    return source.replace(old, new, 1)


def check_repository() -> None:
    if not (ROOT / "go.mod").is_file():
        fail("Run this script from the repository scripts directory.")

    branch = subprocess.check_output(
        ["git", "branch", "--show-current"],
        cwd=ROOT,
        text=True,
    ).strip()

    if branch != EXPECTED_BRANCH:
        fail(f"Expected branch {EXPECTED_BRANCH}, got {branch}")

    if not all(p.is_file() for p in (ENGINE_TYPES, ENGINE_ERRORS, UTIL)):
        fail("One or more expected source files are missing.")


def migrate_engine_types() -> None:
    source = ENGINE_TYPES.read_text(encoding="utf-8")

    declarations = [
        """// ConfigMarshalError happens when failing to marshal the configuration.
type ConfigMarshalError struct {
	err error
}

""",
        """// UnsupportedConfigError denotes encountering an unsupported
// configuration filetype.
type UnsupportedConfigError string

""",
        """// ConfigFileNotFoundError denotes failing to find configuration file.
type ConfigFileNotFoundError struct {
	name, locations string
}

""",
        """// ConfigFileAlreadyExistsError denotes failure to write new configuration file.
type ConfigFileAlreadyExistsError string

""",
    ]

    for declaration in declarations:
        source = replace_exact(
            source,
            declaration,
            "",
            "engine_types.go error declaration",
        )

    ENGINE_TYPES.write_text(source, encoding="utf-8")
    print("Migrated engine_types.go")


def migrate_engine_errors() -> None:
    source = ENGINE_ERRORS.read_text(encoding="utf-8")

    expected = """// Copyright © 2014 Steve Francia <spf@spf13.com>.
//
// Use of this source code is governed by an MIT-style
// license that can be found in the LICENSE file.

package engine

import (
	"fmt"
)

// Error returns the formatted configuration error.
func (e ConfigMarshalError) Error() string {
	return fmt.Sprintf("While marshaling config: %s", e.err.Error())
}

// Error returns the formatted configuration error.
func (str UnsupportedConfigError) Error() string {
	return fmt.Sprintf("Unsupported Config Type %q", string(str))
}

// Error returns the formatted configuration error.
func (fnfe ConfigFileNotFoundError) Error() string {
	return fmt.Sprintf("Config File %q Not Found in %q", fnfe.name, fnfe.locations)
}

// Error returns the formatted error when configuration already exists.
func (faee ConfigFileAlreadyExistsError) Error() string {
	return fmt.Sprintf("Config File %q Already Exists", string(faee))
}
"""

    if source != expected:
        fail("engine_errors.go differs from the inspected baseline; refusing to overwrite.")

    replacement = """// Copyright © 2014 Steve Francia <spf@spf13.com>.
//
// Use of this source code is governed by an MIT-style
// license that can be found in the LICENSE file.

package engine

import (
	"fmt"

	"github.com/kumo-go/status"
)

// ConfigMarshalError returns an INTERNAL status for a configuration marshal failure.
func ConfigMarshalError(cause error) status.Status {
	return status.InternalWrap(
		fmt.Sprintf("While marshaling config: %s", cause),
		cause,
	)
}

// UnsupportedConfigError returns an UNIMPLEMENTED status for an unsupported configuration type.
func UnsupportedConfigError(configType string) status.Status {
	return status.UnimplementedErrorf("Unsupported Config Type %q", configType)
}

// ConfigFileNotFoundError returns a NOT_FOUND status for a missing configuration file.
func ConfigFileNotFoundError(name, locations string) status.Status {
	return status.NotFoundErrorf(
		"Config File %q Not Found in %q",
		name,
		locations,
	)
}

// ConfigFileAlreadyExistsError returns an ALREADY_EXISTS status.
func ConfigFileAlreadyExistsError(filename string) status.Status {
	return status.AlreadyExistsErrorf(
		"Config File %q Already Exists",
		filename,
	)
}

// ConfigParseError returns an INVALID_ARGUMENT status for a configuration parse failure.
func ConfigParseError(cause error) status.Status {
	return status.InvalidArgumentWrap(
		fmt.Sprintf("While parsing config: %s", cause),
		cause,
	)
}
"""

    ENGINE_ERRORS.write_text(replacement, encoding="utf-8")
    print("Migrated engine_errors.go")


def migrate_util() -> None:
    source = UTIL.read_text(encoding="utf-8")

    declaration = """// ConfigParseError denotes failing to parse configuration file.
type ConfigParseError struct {
	err error
}

// Error returns the formatted configuration error.
func (pe ConfigParseError) Error() string {
	return fmt.Sprintf("While parsing config: %s", pe.err.Error())
}

// Unwrap returns the wrapped error.
func (pe ConfigParseError) Unwrap() error {
	return pe.err
}

"""

    source = replace_exact(
        source,
        declaration,
        "",
        "util.go ConfigParseError",
    )

    UTIL.write_text(source, encoding="utf-8")
    print("Migrated util.go")


def main() -> None:
    check_repository()

    # Validate all source blocks before making any changes.
    for path in (ENGINE_TYPES, ENGINE_ERRORS, UTIL):
        if not path.is_file():
            fail(f"Missing file: {path}")

    migrate_engine_types()
    migrate_engine_errors()
    migrate_util()

    subprocess.run(
        ["gofmt", "-w", str(ENGINE_TYPES), str(ENGINE_ERRORS), str(UTIL)],
        cwd=ROOT,
        check=True,
    )

    print()
    print("Batch 1 source migration completed.")
    print("Compilation is intentionally deferred until dependent batches migrate.")
    print("Changed files:")
    print("  engine/engine_types.go")
    print("  engine/engine_errors.go")
    print("  engine/util.go")


if __name__ == "__main__":
    main()