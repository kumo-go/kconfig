
#!/usr/bin/env python3
from pathlib import Path
import re
import subprocess
import sys


def find_root() -> Path:
    current = Path(__file__).resolve().parent

    for path in (current, *current.parents):
        if (path / ".git").exists() and (path / "viper" / "get_status.go").is_file():
            return path

    raise RuntimeError("Cannot locate repository root or viper/get_status.go")


def main() -> None:
    root = find_root()
    source = root / "viper" / "get_status.go"
    target = root / "viper" / "get_status_test.go"

    implementation = source.read_text(encoding="utf-8")

    methods = (
        "GetStringE",
        "GetBoolE",
        "GetIntE",
        "GetFloat64E",
    )

    for method in methods:
        if not re.search(r"func\s+\(v\s+\*Engine\)\s+" + method + r"\s*\(", implementation):
            raise RuntimeError(f"Missing implementation: {method}")

    if '"github.com/kumo-go/status"' in implementation:
        raise RuntimeError("Engine implementation must not depend on Kumo Status")

    if target.exists():
        raise RuntimeError(
            f"{target.relative_to(root)} already exists; refusing to overwrite"
        )

    test_source = r'''package viper

import "testing"

func TestGetEValues(t *testing.T) {
    v := New()

    v.Set("string_value", "hello")
    v.Set("bool_value", true)
    v.Set("int_value", 42)
    v.Set("float_value", 3.14)

    tests := []struct {
        name string
        run  func() (any, error)
        want any
    }{
        {
            name: "string",
            run: func() (any, error) {
                return v.GetStringE("string_value")
            },
            want: "hello",
        },
        {
            name: "bool",
            run: func() (any, error) {
                return v.GetBoolE("bool_value")
            },
            want: true,
        },
        {
            name: "int",
            run: func() (any, error) {
                return v.GetIntE("int_value")
            },
            want: 42,
        },
        {
            name: "float64",
            run: func() (any, error) {
                return v.GetFloat64E("float_value")
            },
            want: 3.14,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := tt.run()
            if err != nil {
                t.Fatalf("unexpected error: %v", err)
            }
            if got != tt.want {
                t.Fatalf("got %#v, want %#v", got, tt.want)
            }
        })
    }
}

func TestGetEConversions(t *testing.T) {
    v := New()

    v.Set("bool_value", "true")
    v.Set("int_value", "42")
    v.Set("float_value", "3.14")
    v.Set("string_value", 123)

    if got, err := v.GetBoolE("bool_value"); err != nil || got != true {
        t.Fatalf("GetBoolE: got %v, err %v", got, err)
    }

    if got, err := v.GetIntE("int_value"); err != nil || got != 42 {
        t.Fatalf("GetIntE: got %v, err %v", got, err)
    }

    if got, err := v.GetFloat64E("float_value"); err != nil || got != 3.14 {
        t.Fatalf("GetFloat64E: got %v, err %v", got, err)
    }

    if got, err := v.GetStringE("string_value"); err != nil || got != "123" {
        t.Fatalf("GetStringE: got %q, err %v", got, err)
    }
}

func TestGetEConversionErrors(t *testing.T) {
    v := New()

    v.Set("invalid_bool", "not-a-bool")
    v.Set("invalid_int", "not-an-int")
    v.Set("invalid_float", "not-a-float")

    tests := []struct {
        name string
        run  func() error
    }{
        {
            name: "bool",
            run: func() error {
                _, err := v.GetBoolE("invalid_bool")
                return err
            },
        },
        {
            name: "int",
            run: func() error {
                _, err := v.GetIntE("invalid_int")
                return err
            },
        },
        {
            name: "float64",
            run: func() error {
                _, err := v.GetFloat64E("invalid_float")
                return err
            },
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            if err := tt.run(); err == nil {
                t.Fatal("expected conversion error, got nil")
            }
        })
    }
}

func TestGetEMissingKeys(t *testing.T) {
    v := New()

    tests := []struct {
        name string
        run  func() error
    }{
        {
            name: "string",
            run: func() error {
                _, err := v.GetStringE("missing")
                return err
            },
        },
        {
            name: "bool",
            run: func() error {
                _, err := v.GetBoolE("missing")
                return err
            },
        },
        {
            name: "int",
            run: func() error {
                _, err := v.GetIntE("missing")
                return err
            },
        },
        {
            name: "float64",
            run: func() error {
                _, err := v.GetFloat64E("missing")
                return err
            },
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            if err := tt.run(); err == nil {
                t.Fatal("expected missing-key error, got nil")
            }
        })
    }
}
'''

    target.write_text(test_source, encoding="utf-8")
    print(f"Created: {target.relative_to(root)}")

    subprocess.run(
        ["gofmt", "-w", str(target)],
        cwd=root,
        check=True,
    )

    print("Running Engine tests...")
    subprocess.run(
        ["go", "test", "./viper"],
        cwd=root,
        check=True,
    )

    print("All Engine getter tests passed.")


if __name__ == "__main__":
    try:
        main()
    except Exception as exc:
        print(f"ERROR: {exc}", file=sys.stderr)
        sys.exit(1)
