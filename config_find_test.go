package kconfig

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kumo-go/kconfig/finder"
	"github.com/kumo-go/kconfig/identity"
)

func writeFinderConfig(t *testing.T, dir, name, content string) string {
	t.Helper()

	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write config file %q: %v", path, err)
	}

	return path
}

func newFinderTestConfig(t *testing.T) *Config {
	t.Helper()

	return &Config{
		Creator: NewEngineConfig,
	}
}

func requireFinderLoadSuccess(t *testing.T, m *Config, id identity.Identity, want string) {
	t.Helper()

	got, st := m.LoadIdentity(id)
	if !st.Ok() {
		t.Fatalf("LoadIdentity() failed: %v", st)
	}
	if got == nil {
		t.Fatal("LoadIdentity() returned nil configuration")
	}

	value, st := got.GetString("name")
	if !st.Ok() {
		t.Fatalf("GetString(name) failed: %v", st)
	}
	if value != want {
		t.Fatalf("name = %q, want %q", value, want)
	}

	if m.OnlineConfig == nil {
		t.Fatal("OnlineConfig was not updated")
	}
	if m.ObservedConfig == nil {
		t.Fatal("ObservedConfig was not updated")
	}
}

// FindFile -> LoadIdentity
func TestConfigLoadIdentityFromFindFile(t *testing.T) {
	dir := t.TempDir()

	writeFinderConfig(t, dir, "app.yaml", "name: kumo\n")

	// FindFile should infer the registered configuration extension.
	identities, st := finder.FindFile("app", dir)
	if !st.Ok() {
		t.Fatalf("FindFile() failed: %v", st)
	}
	if len(identities) != 1 {
		t.Fatalf("FindFile() returned %d identities, want 1", len(identities))
	}

	id := identities[0]

	if id.Type != identity.YamlType {
		t.Fatalf("Identity.Type = %v, want YamlType", id.Type)
	}

	expectedPath, err := filepath.Abs(filepath.Join(dir, "app.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if id.Url.LocalPath() != expectedPath {
		t.Fatalf(
			"Identity.LocalPath() = %q, want %q",
			id.Url.LocalPath(),
			expectedPath,
		)
	}

	m := newFinderTestConfig(t)
	requireFinderLoadSuccess(t, m, id, "kumo")
}

// FindPath -> LoadIdentity
func TestConfigLoadIdentityFromFindPath(t *testing.T) {
	dir := t.TempDir()
	path := writeFinderConfig(t, dir, "config.json", `{"name":"kumo"}`)

	identities, st := finder.FindPath(path)
	if !st.Ok() {
		t.Fatalf("FindPath() failed: %v", st)
	}
	if len(identities) != 1 {
		t.Fatalf("FindPath() returned %d identities, want 1", len(identities))
	}

	id := identities[0]

	if id.Type != identity.JsonType {
		t.Fatalf("Identity.Type = %v, want JsonType", id.Type)
	}

	m := newFinderTestConfig(t)
	requireFinderLoadSuccess(t, m, id, "kumo")
}

// FindGlob -> select Identity -> LoadIdentity
func TestConfigLoadIdentityFromFindGlob(t *testing.T) {
	dir := t.TempDir()

	writeFinderConfig(t, dir, "app.yaml", "name: yaml\n")
	writeFinderConfig(t, dir, "app.json", `{"name":"json"}`)

	identities, st := finder.FindGlob("app.*", dir)

	// Multiple matches are returned together with a non-OK status.
	if st.Ok() {
		t.Fatal("FindGlob() expected a non-OK status for multiple matches")
	}
	if len(identities) != 2 {
		t.Fatalf("FindGlob() returned %d identities, want 2", len(identities))
	}

	// The caller chooses the desired Identity.
	var selected *identity.Identity
	for i := range identities {
		if identities[i].Type == identity.YamlType {
			selected = &identities[i]
			break
		}
	}

	if selected == nil {
		t.Fatal("FindGlob() did not return the YAML identity")
	}

	m := newFinderTestConfig(t)
	requireFinderLoadSuccess(t, m, *selected, "yaml")
}

// FindFile -> NotFound
func TestConfigFinderNoMatch(t *testing.T) {
	dir := t.TempDir()

	identities, st := finder.FindFile("missing", dir)
	if st.Ok() {
		t.Fatal("FindFile() expected a non-OK status")
	}
	if len(identities) != 0 {
		t.Fatalf("FindFile() returned %d identities, want 0", len(identities))
	}

	m := newFinderTestConfig(t)
	if m.OnlineConfig != nil {
		t.Fatal("OnlineConfig should initially be nil")
	}
}

// LoadIdentity rejects non-local identities.
func TestConfigLoadIdentityRejectsNonLocalIdentity(t *testing.T) {
	id, err := identity.NewIdentity("https://example.com/config.yaml")
	if err != nil {
		t.Fatalf("NewIdentity() failed: %v", err)
	}

	m := newFinderTestConfig(t)

	got, st := m.LoadIdentity(*id)
	if st.Ok() {
		t.Fatal("LoadIdentity() expected an error for HTTP identity")
	}
	if got != nil {
		t.Fatal("LoadIdentity() should return nil configuration")
	}
	if m.OnlineConfig != nil {
		t.Fatal("OnlineConfig should not be updated")
	}
}

// LoadIdentity rejects an empty local path.
func TestConfigLoadIdentityRejectsEmptyPath(t *testing.T) {
	m := newFinderTestConfig(t)

	got, st := m.LoadIdentity(identity.Identity{})
	if st.Ok() {
		t.Fatal("LoadIdentity() expected an error for empty identity")
	}
	if got != nil {
		t.Fatal("LoadIdentity() should return nil configuration")
	}
	if m.OnlineConfig != nil {
		t.Fatal("OnlineConfig should not be updated")
	}
}

// A failed load must not publish a partially initialized configuration.
func TestConfigLoadIdentityFailureDoesNotPublish(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "missing.yaml")

	id, err := identity.NewIdentity(path)
	if err != nil {
		t.Fatalf("NewIdentity() failed: %v", err)
	}

	m := newFinderTestConfig(t)

	got, st := m.LoadIdentity(*id)
	if st.Ok() {
		t.Fatal("LoadIdentity() expected an error for missing file")
	}
	if got != nil {
		t.Fatal("LoadIdentity() should return nil configuration")
	}
	if m.OnlineConfig != nil {
		t.Fatal("OnlineConfig should not be updated after failed load")
	}
	if m.ObservedConfig != nil {
		t.Fatal("ObservedConfig should not be updated after failed load")
	}
}
