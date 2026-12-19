
#!/usr/bin/env python3
"""Migrate kconfig URI path handling to Parse + KeyPath."""

from __future__ import annotations

import subprocess
import sys
from pathlib import Path

BASE_COMMIT = "8c5638687ed45e7e4fd7b0da08502ccf6f902acd"
BRANCH = "feat/observe_dev"

ROOT = Path(__file__).resolve().parents[1]


def run(*args: str) -> str:
    return subprocess.check_output(args, cwd=ROOT, text=True).strip()


def fail(message: str) -> None:
    print(f"ERROR: {message}", file=sys.stderr)
    raise SystemExit(1)


def replace_once(files: dict[Path, str], path: str, old: str, new: str) -> None:
    target = ROOT / path
    if target not in files:
        files[target] = target.read_text()
    content = files[target]
    count = content.count(old)
    if count != 1:
        fail(f"{path}: expected exactly one replacement anchor, found {count}\n{old[:300]}")
    files[target] = content.replace(old, new, 1)


def check_environment() -> None:
    branch = run("git", "branch", "--show-current")
    if branch != BRANCH:
        fail(f"expected branch {BRANCH}, got {branch}")

    head = run("git", "rev-parse", "HEAD")
    if run("git", "merge-base", "--is-ancestor", BASE_COMMIT, "HEAD") == "":
        pass

    dirty = run("git", "status", "--porcelain")
    if dirty:
        fail("working tree is not clean; commit or stash changes before migration")

    if not (ROOT / "identity/uri.go").is_file():
        fail("not a kconfig repository root")


def build_changes() -> dict[Path, str]:
    files: dict[Path, str] = {}

    # identity/uri.go: Parse becomes the only construction entry point.
    replace_once(
        files,
        "identity/uri.go",
        """// Parse parses a URI or local filesystem path.
func Parse(raw string) (*Uri, error) {
""",
        """// Parse parses a URI or local filesystem path and normalizes its resource key.
func Parse(raw string) (*Uri, error) {
	uri, err := parseURI(raw)
	if err != nil {
		return nil, err
	}

	if err := uri.Normalize(); err != nil {
		return nil, fmt.Errorf("normalize URI %q: %w", raw, err)
	}

	return uri, nil
}

func parseURI(raw string) (*Uri, error) {
""",
    )

    replace_once(
        files,
        "identity/uri.go",
        """// LocalPath returns the local filesystem path.
func (u *Uri) LocalPath() string {
	if u == nil || u.Type != LocalFileType {
		return ""
	}

	if u.Host != "" {
		return filepath.Join(string(filepath.Separator)+string(filepath.Separator)+u.Host, filepath.FromSlash(u.Path))
	}

	return filepath.FromSlash(u.Path)
}
""",
        """// LocalPath returns the normalized local filesystem path.
func (u *Uri) LocalPath() string {
	if u == nil || u.Type != LocalFileType {
		return ""
	}

	return u.KeyPath
}
""",
    )

    replace_once(
        files,
        "identity/uri.go",
        """// Normalize normalizes the URI resource path into KeyPath.
func (u *Uri) Normalize() error {
	if u == nil {
		return fmt.Errorf("URI cannot be nil")
	}

	switch u.Type {
	case LocalFileType:
		path := u.LocalPath()
		if path == "" {
			return fmt.Errorf("local file path cannot be empty")
		}

		abs, err := filepath.Abs(path)
		if err != nil {
			return fmt.Errorf("normalize local file path %q: %w", path, err)
		}

		u.KeyPath = filepath.Clean(abs)

	case EtcdType, RedisType:
		if u.Path == "" {
			return fmt.Errorf("URI path cannot be empty")
		}
		u.KeyPath = u.Path

	case HTTPType, HTTPSType:
		if u.Path == "" {
			u.KeyPath = "/"
		} else {
			u.KeyPath = u.Path
		}

	default:
		return fmt.Errorf("unsupported URI type: %d", u.Type)
	}

	return nil
}
""",
        """// Normalize normalizes the URI resource path into KeyPath.
// It is idempotent and never modifies Path.
func (u *Uri) Normalize() error {
	if u == nil {
		return fmt.Errorf("URI cannot be nil")
	}

	switch u.Type {
	case LocalFileType:
		path := u.Path
		if path == "" {
			return fmt.Errorf("local file path cannot be empty")
		}

		// A file URI with a host represents a UNC/network path.
		if u.Host != "" {
			if runtime.GOOS == "windows" {
				path = `\\\\` + u.Host + `\\` +
					strings.TrimLeft(filepath.FromSlash(path), `\\\\/`)
			} else {
				path = "//" + u.Host + "/" +
					strings.TrimLeft(filepath.ToSlash(path), "/")
			}
		} else {
			// Windows file URIs commonly use /C:/path.
			if runtime.GOOS == "windows" &&
				len(path) >= 3 &&
				path[0] == '/' &&
				path[2] == ':' {
				path = path[1:]
			}
			path = filepath.FromSlash(path)
		}

		if path == "" {
			return fmt.Errorf("local file path cannot be empty")
		}

		abs, err := filepath.Abs(path)
		if err != nil {
			return fmt.Errorf("normalize local file path %q: %w", path, err)
		}
		u.KeyPath = filepath.Clean(abs)

	case EtcdType:
		// Preserve the existing Etcd key rule: remove exactly one slash.
		u.KeyPath = strings.TrimPrefix(u.Path, "/")
		if u.KeyPath == "" {
			return fmt.Errorf("etcd key cannot be empty")
		}

	case RedisType:
		// Redis keys are opaque; do not clean or trim them.
		if u.Path == "" {
			return fmt.Errorf("Redis key cannot be empty")
		}
		u.KeyPath = u.Path

	case HTTPType, HTTPSType:
		if u.Path == "" {
			u.KeyPath = "/"
		} else {
			u.KeyPath = u.Path
		}

	default:
		return fmt.Errorf("unsupported URI type: %d", u.Type)
	}

	return nil
}
""",
    )

    # identity/identity.go
    replace_once(
        files,
        "identity/identity.go",
        "Type: detectConfigType(uri.Path),",
        "Type: detectConfigType(uri.KeyPath),",
    )

    # observe/types.go: common defensive normalization for Bootstrap.
    replace_once(
        files,
        "observe/types.go",
        """type Observer interface {
""",
        """// normalizeIdentityURI normalizes a copy of the configuration identity URI.
func normalizeIdentityURI(uri identity.Uri) (identity.Uri, status.Status) {
	if err := uri.Normalize(); err != nil {
		return identity.Uri{}, status.InvalidArgumentWrap(
			"invalid configuration identity URI",
			err,
		)
	}

	return uri, status.OkStatus()
}

type Observer interface {
""",
    )

    # LocalFileObserver.
    replace_once(
        files,
        "observe/fsnotify_local_file.go",
        """	path, st := localFilePath(option.Identity.Url)
	if !st.Ok() {
		return "", st
	}

	path, err := filepath.Abs(path)
	if err != nil {
		return "", status.InternalWrap(
			"failed to resolve configuration file path",
			err,
		)
	}
	path = filepath.Clean(path)
""",
        """	uri, st := normalizeIdentityURI(option.Identity.Url)
	if !st.Ok() {
		return "", st
	}

	path, st := localFilePath(uri)
	if !st.Ok() {
		return "", st
	}
""",
    )

    # PeriodLocalObserver.
    replace_once(
        files,
        "observe/period_local_file.go",
        """	path, st := localFilePath(option.Identity.Url)
	if !st.Ok() {
		return "", st
	}
""",
        """	uri, st := normalizeIdentityURI(option.Identity.Url)
	if !st.Ok() {
		return "", st
	}

	path, st := localFilePath(uri)
	if !st.Ok() {
		return "", st
	}
""",
    )

    replace_once(
        files,
        "observe/period_local_file.go",
        '''import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
''',
        '''import (
	"context"
	"os"
	"sync"
''',
    )

    replace_once(
        files,
        "observe/period_local_file.go",
        """func localFilePath(uri identity.Uri) (string, status.Status) {
	if uri.Type != identity.LocalFileType {
		return "", status.InvalidArgumentErrorf(
			"unsupported URI type for local file observer",
		)
	}

	path := uri.Path
	if path == "" {
		return "", status.InvalidArgumentErrorf(
			"local configuration file path must not be empty",
		)
	}

	if uri.Host != "" {
		// A file URI with a host represents a UNC/network path.
		if runtime.GOOS == "windows" {
			path = `\\\\` + uri.Host + `\\` +
				strings.TrimLeft(filepath.FromSlash(path), `\\\\/`)
		} else {
			path = "//" + uri.Host + "/" +
				strings.TrimLeft(filepath.ToSlash(path), "/")
		}
	} else {
		// Windows file URIs commonly use /C:/path.
		if runtime.GOOS == "windows" &&
			len(path) >= 3 &&
			path[0] == '/' &&
			path[2] == ':' {
			path = path[1:]
		}

		path = filepath.FromSlash(path)
	}

	if path == "" {
		return "", status.InvalidArgumentErrorf(
			"local configuration file path must not be empty",
		)
	}

	return filepath.Clean(path), status.OkStatus()
}
""",
        """func localFilePath(uri identity.Uri) (string, status.Status) {
	if uri.Type != identity.LocalFileType {
		return "", status.InvalidArgumentErrorf(
			"unsupported URI type for local file observer",
		)
	}

	if uri.KeyPath == "" {
		return "", status.InvalidArgumentErrorf(
			"local configuration file path must not be empty",
		)
	}

	return uri.KeyPath, status.OkStatus()
}
""",
    )

    # HTTPObserver.
    replace_once(
        files,
        "observe/httpfs.go",
        """	if uri.Type != identity.HTTPType && uri.Type != identity.HTTPSType {
		return "", status.InvalidArgumentErrorf(
			"HTTP observer requires an HTTP or HTTPS identity",
		)
	}

	requestURL, err := buildHTTPURL(uri)
""",
        """	if uri.Type != identity.HTTPType && uri.Type != identity.HTTPSType {
		return "", status.InvalidArgumentErrorf(
			"HTTP observer requires an HTTP or HTTPS identity",
		)
	}

	var st status.Status
	uri, st = normalizeIdentityURI(uri)
	if !st.Ok() {
		return "", st
	}

	requestURL, err := buildHTTPURL(uri)
""",
    )

    replace_once(
        files,
        "observe/httpfs.go",
        "Path:     uri.Path,",
        "Path:     uri.KeyPath,",
    )

    # EtcdObserver.
    replace_once(
        files,
        "observe/etcd.go",
        """	if uri.Type != identity.EtcdType {
		return "", status.InvalidArgumentErrorf(
			"etcd observer requires an etcd identity",
		)
	}

	key := strings.TrimPrefix(uri.Path, "/")
""",
        """	if uri.Type != identity.EtcdType {
		return "", status.InvalidArgumentErrorf(
			"etcd observer requires an etcd identity",
		)
	}

	var st status.Status
	uri, st = normalizeIdentityURI(uri)
	if !st.Ok() {
		return "", st
	}

	key := uri.KeyPath
""",
    )

    # RedisObserver.
    replace_once(
        files,
        "observe/redis.go",
        """	if uri.Type != identity.RedisType {
		return "", status.InvalidArgumentErrorf(
			"Redis observer requires a Redis identity",
		)
	}

	if uri.Path == "" {
""",
        """	if uri.Type != identity.RedisType {
		return "", status.InvalidArgumentErrorf(
			"Redis observer requires a Redis identity",
		)
	}

	var st status.Status
	uri, st = normalizeIdentityURI(uri)
	if !st.Ok() {
		return "", st
	}

	if uri.KeyPath == "" {
""",
    )

    replace_once(
        files,
        "observe/redis.go",
        "client.Get(ctx, uri.Path)",
        "client.Get(ctx, uri.KeyPath)",
    )
    replace_once(
        files,
        "observe/redis.go",
        'uri.Path,\\n\\t\\t\\t)',
        'uri.KeyPath,\\n\\t\\t\\t)',
    )
    replace_once(
        files,
        "observe/redis.go",
        "o.key = uri.Path",
        "o.key = uri.KeyPath",
    )

    return files


def main() -> None:
    check_environment()

    print("[1/5] Checking migration anchors")
    changes = build_changes()

    # Validate all replacements before changing any file.
    for path, content in changes.items():
        if not content:
            fail(f"empty output generated for {path.relative_to(ROOT)}")

    print("[2/5] Writing migrated files")
    for path, content in changes.items():
        path.write_text(content)

    print("[3/5] Running gofmt")
    changed_go_files = [str(path.relative_to(ROOT)) for path in changes]
    subprocess.check_call(["gofmt", "-w", *changed_go_files], cwd=ROOT)

    print("[4/5] Checking remaining observer Path references")
    checks = {
        "observe/httpfs.go": ["Path:     uri.Path,"],
        "observe/etcd.go": ["uri.Path"],
        "observe/redis.go": ["uri.Path"],
        "observe/period_local_file.go": ["uri.Path"],
        "observe/fsnotify_local_file.go": ["uri.Path"],
    }

    for filename, needles in checks.items():
        content = (ROOT / filename).read_text()
        for needle in needles:
            if needle in content:
                fail(f"{filename}: legacy path reference remains: {needle}")

    print("[5/5] Migration completed")
    for path in sorted(changes):
        print(f"  {path.relative_to(ROOT)}")

    print()
    print("Run tests:")
    print("  go test ./identity -count=1")
    print("  go test ./observe -count=1")
    print("  go test -race ./observe -count=1")
    print("  go test ./...")


if __name__ == "__main__":
    main()
