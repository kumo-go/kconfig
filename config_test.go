package kconfig

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kumo-go/kconfig/identity"
	"github.com/kumo-go/kconfig/observe"
	"github.com/kumo-go/status"
)

type managerTestRegistry struct {
	triggers []ConfigTrigger
}

func (r *managerTestRegistry) ConfigTriggers() []ConfigTrigger {
	return r.triggers
}

type managerTestTrigger struct {
	prefix string

	onLoad   func(ConfigCore, ConfigCore, ConfigCore) status.Status
	onUpdate func(ConfigCore, ConfigCore, ConfigCore) status.Status

	loadCalls   int
	updateCalls int
}

func (t *managerTestTrigger) Prefix() string {
	return t.prefix
}

func (t *managerTestTrigger) OnLoad(bg, load, out ConfigCore) status.Status {
	t.loadCalls++
	if t.onLoad != nil {
		return t.onLoad(bg, load, out)
	}
	return status.OkStatus()
}

func (t *managerTestTrigger) OnUpdate(online, load, out ConfigCore) status.Status {
	t.updateCalls++
	if t.onUpdate != nil {
		return t.onUpdate(online, load, out)
	}
	return status.OkStatus()
}

func newManagerTestConfig(t *testing.T, name string) ConfigCore {
	t.Helper()

	c := NewEngineConfig(name)
	if c == nil {
		t.Fatal("NewEngineConfig returned nil")
	}
	return c
}

func writeManagerTestConfig(t *testing.T, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write config file: %v", err)
	}
	return path
}

func requireManagerStatusOK(t *testing.T, st status.Status) {
	t.Helper()

	if !st.Ok() {
		t.Fatalf("expected OK status, got: %v", st)
	}
}

func requireManagerStatusError(t *testing.T, st status.Status) {
	t.Helper()

	if st.Ok() {
		t.Fatal("expected non-OK status")
	}
}

func requireManagerString(t *testing.T, c ConfigViewCore, key, want string) {
	t.Helper()

	if c == nil {
		t.Fatalf("configuration is nil when reading key %q", key)
	}

	got, st := c.GetString(key)
	if !st.Ok() {
		t.Fatalf("GetString(%q) failed: %v", key, st)
	}
	if got != want {
		t.Fatalf("GetString(%q) = %q, want %q", key, got, want)
	}
}

// -----------------------------------------------------------------------------
// Config accessors
// -----------------------------------------------------------------------------

func TestConfigManagerConfigAccessors(t *testing.T) {
	bg := newManagerTestConfig(t, "background")
	bg.SetString("name", "background")

	online := newManagerTestConfig(t, "online")
	online.SetString("name", "online")

	observed := newManagerTestConfig(t, "observed")
	observed.SetString("name", "observed")

	m := Config{
		bgConfig:       bg,
		onlineConfig:   online,
		observedConfig: observed,
	}

	requireManagerString(t, m.Background(), "name", "background")
	requireManagerString(t, m.Online(), "name", "online")
	requireManagerString(t, m.Observed(), "name", "observed")

	// Accessors return independent read-only snapshots.
	bgView := m.Background()
	onlineView := m.Online()
	observedView := m.Observed()

	bg.SetString("name", "changed-background")
	online.SetString("name", "changed-online")
	observed.SetString("name", "changed-observed")

	requireManagerString(t, bgView, "name", "background")
	requireManagerString(t, onlineView, "name", "online")
	requireManagerString(t, observedView, "name", "observed")
}

func TestConfigManagerConfigAccessorsNil(t *testing.T) {
	m := Config{}

	if m.Background() != nil {
		t.Fatal("Background() should return nil")
	}
	if m.Online() != nil {
		t.Fatal("Online() should return nil")
	}
	if m.Observed() != nil {
		t.Fatal("Observed() should return nil")
	}
}

func TestConfigManagerSetBackground(t *testing.T) {
	source := newManagerTestConfig(t, "background")
	source.SetString("name", "original")

	m := Config{}

	st := m.SetBackground(source)
	requireManagerStatusOK(t, st)

	requireManagerString(t, m.Background(), "name", "original")

	// SetBackground must not retain the caller's mutable configuration.
	source.SetString("name", "changed")

	requireManagerString(t, m.Background(), "name", "original")
}

func TestConfigManagerSetBackgroundNil(t *testing.T) {
	m := Config{}

	st := m.SetBackground(nil)
	requireManagerStatusError(t, st)

	if m.Background() != nil {
		t.Fatal("background configuration should remain nil")
	}
}

// -----------------------------------------------------------------------------
// LoadLocalFile
// -----------------------------------------------------------------------------

func TestConfigManagerLoadLocalFileValidation(t *testing.T) {
	tests := []struct {
		name    string
		manager *Config
		path    string
	}{
		{
			name: "empty path",
			manager: &Config{
				Creator: NewEngineConfig,
			},
			path: "",
		},
		{
			name:    "nil creator",
			manager: &Config{},
			path:    "config.yaml",
		},
		{
			name: "nil config creator result",
			manager: &Config{
				Creator: func(string) ConfigCore {
					return nil
				},
			},
			path: "config.yaml",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, st := tt.manager.LoadLocalFile(tt.path)

			requireManagerStatusError(t, st)
			if got != nil {
				t.Fatal("expected nil configuration")
			}
		})
	}
}

func TestConfigManagerLoadLocalFileLoadFailure(t *testing.T) {
	m := Config{
		Creator: NewEngineConfig,
	}

	got, st := m.LoadLocalFile(
		filepath.Join(t.TempDir(), "missing.yaml"),
	)

	requireManagerStatusError(t, st)
	if got != nil {
		t.Fatal("expected nil configuration")
	}
	if m.Online() != nil {
		t.Fatal("Online() should not be updated")
	}
}

func TestConfigManagerLoadLocalFileInitialLoad(t *testing.T) {
	path := writeManagerTestConfig(t, "name: initial\n")

	m := Config{
		Creator: NewEngineConfig,
	}

	got, st := m.LoadLocalFile(path)
	requireManagerStatusOK(t, st)

	if got == nil {
		t.Fatal("expected configuration")
	}

	requireManagerString(t, got, "name", "initial")

	if m.Online() == nil {
		t.Fatal("Online() was not updated")
	}

	if m.Observed() == nil {
		t.Fatal("Observed() was not updated")
	}

	// The returned configuration must be independent from the manager state.
	got.SetString("name", "changed")

	requireManagerString(t, m.Online(), "name", "initial")
	requireManagerString(t, m.Observed(), "name", "initial")
}

func TestConfigManagerLoadLocalFileUsesOnLoad(t *testing.T) {
	path := writeManagerTestConfig(t, "name: initial\n")

	trigger := &managerTestTrigger{
		prefix: "test",
		onLoad: func(bg, load, out ConfigCore) status.Status {
			value, st := load.GetString("name")
			if !st.Ok() {
				return st
			}

			out.SetString("processed", value)
			return status.OkStatus()
		},
	}

	m := Config{
		Creator:        NewEngineConfig,
		ConfigRegistry: &managerTestRegistry{triggers: []ConfigTrigger{trigger}},
	}

	got, st := m.LoadLocalFile(path)
	requireManagerStatusOK(t, st)

	if trigger.loadCalls != 1 {
		t.Fatalf("OnLoad calls = %d, want 1", trigger.loadCalls)
	}

	if trigger.updateCalls != 0 {
		t.Fatalf("OnUpdate calls = %d, want 0", trigger.updateCalls)
	}

	requireManagerString(t, got, "processed", "initial")
}

func TestConfigManagerLoadLocalFileUsesOnChange(t *testing.T) {
	path := writeManagerTestConfig(t, "name: first\n")

	trigger := &managerTestTrigger{
		prefix: "test",
		onLoad: func(_, load, out ConfigCore) status.Status {
			value, st := load.GetString("name")
			if !st.Ok() {
				return st
			}
			out.SetString("processed", value)
			return status.OkStatus()
		},
		onUpdate: func(online, load, out ConfigCore) status.Status {
			oldValue, st := online.GetString("processed")
			if !st.Ok() {
				return st
			}

			newValue, st := load.GetString("name")
			if !st.Ok() {
				return st
			}

			out.SetString("previous", oldValue)
			out.SetString("processed", newValue)
			return status.OkStatus()
		},
	}

	m := Config{
		Creator:        NewEngineConfig,
		ConfigRegistry: &managerTestRegistry{triggers: []ConfigTrigger{trigger}},
	}

	// Initial load.
	got, st := m.LoadLocalFile(path)
	requireManagerStatusOK(t, st)
	requireManagerString(t, got, "processed", "first")

	// Subsequent updates must go through ReceiveItem.
	st = m.ReceiveItem(observe.Item{
		Standard:  m.observer.Standard(),
		NewConfig: "name: second\n",
	})
	requireManagerStatusOK(t, st)

	online := m.Online()

	if trigger.loadCalls != 1 {
		t.Fatalf("OnLoad calls = %d, want 1", trigger.loadCalls)
	}

	if trigger.updateCalls != 1 {
		t.Fatalf("OnUpdate calls = %d, want 1", trigger.updateCalls)
	}

	requireManagerString(t, online, "previous", "first")
	requireManagerString(t, online, "processed", "second")

	// A manager must not be initialized with another configuration source.
	secondPath := writeManagerTestConfig(t, "name: third\n")

	got, st = m.LoadLocalFile(secondPath)
	requireManagerStatusError(t, st)

	if got != nil {
		t.Fatal("expected nil configuration when loading a second source")
	}

	if trigger.loadCalls != 1 || trigger.updateCalls != 1 {
		t.Fatal("triggers should not run when loading a second source")
	}
}

func TestConfigManagerLoadLocalFileTriggerFailure(t *testing.T) {
	path := writeManagerTestConfig(t, "name: initial\n")

	expectedFailure := status.InternalErrorf("trigger failed")

	trigger := &managerTestTrigger{
		onLoad: func(_, _, _ ConfigCore) status.Status {
			return expectedFailure
		},
	}

	m := Config{
		Creator:        NewEngineConfig,
		ConfigRegistry: &managerTestRegistry{triggers: []ConfigTrigger{trigger}},
	}

	got, st := m.LoadLocalFile(path)

	requireManagerStatusError(t, st)
	if got != nil {
		t.Fatal("expected nil configuration")
	}

	if m.Online() != nil {
		t.Fatal("Online() should not be updated after trigger failure")
	}
}

func TestConfigManagerLoadLocalFileNilTrigger(t *testing.T) {
	path := writeManagerTestConfig(t, "name: initial\n")

	trigger := &managerTestTrigger{
		onLoad: func(_, load, out ConfigCore) status.Status {
			value, st := load.GetString("name")
			if !st.Ok() {
				return st
			}
			out.SetString("name", value)
			return status.OkStatus()
		},
	}

	m := Config{
		Creator: NewEngineConfig,
		ConfigRegistry: &managerTestRegistry{
			triggers: []ConfigTrigger{nil, trigger},
		},
	}

	got, st := m.LoadLocalFile(path)
	requireManagerStatusOK(t, st)

	if trigger.loadCalls != 1 {
		t.Fatalf("OnLoad calls = %d, want 1", trigger.loadCalls)
	}

	requireManagerString(t, got, "name", "initial")
}

func TestConfigManagerLoadLocalFileCreatorReturnsNilOutput(t *testing.T) {
	path := writeManagerTestConfig(t, "name: initial\n")

	calls := 0
	m := Config{
		Creator: func(name string) ConfigCore {
			calls++
			if name == "online" {
				return nil
			}
			return NewEngineConfig(name)
		},
		ConfigRegistry: &managerTestRegistry{
			triggers: []ConfigTrigger{
				&managerTestTrigger{},
			},
		},
	}

	got, st := m.LoadLocalFile(path)

	requireManagerStatusError(t, st)
	if got != nil {
		t.Fatal("expected nil configuration")
	}

	if calls != 2 {
		t.Fatalf("Creator calls = %d, want 2", calls)
	}

	if m.Online() != nil {
		t.Fatal("Online() should not be updated")
	}
}

// -----------------------------------------------------------------------------
// OnLoad / OnChange
// -----------------------------------------------------------------------------

func TestConfigManagerOnLoadWithoutTriggers(t *testing.T) {
	source := newManagerTestConfig(t, "source")
	source.SetString("name", "original")

	m := Config{
		Creator: NewEngineConfig,
	}

	got, st := m.OnLoad(source)
	requireManagerStatusOK(t, st)

	if got == nil {
		t.Fatal("expected cloned configuration")
	}

	requireManagerString(t, got, "name", "original")

	got.SetString("name", "changed")
	requireManagerString(t, source, "name", "original")
}

func TestConfigManagerOnLoadWithoutCreator(t *testing.T) {
	source := newManagerTestConfig(t, "source")

	m := Config{
		ConfigRegistry: &managerTestRegistry{
			triggers: []ConfigTrigger{&managerTestTrigger{}},
		},
	}

	got, st := m.OnLoad(source)

	requireManagerStatusError(t, st)
	if got != nil {
		t.Fatal("expected nil configuration")
	}
}

func TestConfigManagerOnLoadNilOutput(t *testing.T) {
	source := newManagerTestConfig(t, "source")

	m := Config{
		Creator: func(string) ConfigCore {
			return nil
		},
		ConfigRegistry: &managerTestRegistry{
			triggers: []ConfigTrigger{&managerTestTrigger{}},
		},
	}

	got, st := m.OnLoad(source)

	requireManagerStatusError(t, st)
	if got != nil {
		t.Fatal("expected nil configuration")
	}
}

func TestConfigManagerOnLoadTriggerFailure(t *testing.T) {
	source := newManagerTestConfig(t, "source")
	expectedFailure := status.InternalErrorf("load trigger failed")

	trigger := &managerTestTrigger{
		onLoad: func(_, _, _ ConfigCore) status.Status {
			return expectedFailure
		},
	}

	m := Config{
		Creator:        NewEngineConfig,
		ConfigRegistry: &managerTestRegistry{triggers: []ConfigTrigger{trigger}},
	}

	got, st := m.OnLoad(source)

	requireManagerStatusError(t, st)
	if got != nil {
		t.Fatal("expected nil configuration")
	}
}

func TestConfigManagerOnChangeWithoutTriggers(t *testing.T) {
	source := newManagerTestConfig(t, "source")
	source.SetString("name", "original")

	m := Config{
		Creator: NewEngineConfig,
	}

	got, st := m.OnChange(source)
	requireManagerStatusOK(t, st)

	if got == nil {
		t.Fatal("expected cloned configuration")
	}

	requireManagerString(t, got, "name", "original")

	got.SetString("name", "changed")
	requireManagerString(t, source, "name", "original")
}

func TestConfigManagerOnChangeTrigger(t *testing.T) {
	online := newManagerTestConfig(t, "online")
	online.SetString("name", "old")

	load := newManagerTestConfig(t, "load")
	load.SetString("name", "new")

	trigger := &managerTestTrigger{
		onUpdate: func(current, incoming, out ConfigCore) status.Status {
			oldValue, st := current.GetString("name")
			if !st.Ok() {
				return st
			}

			newValue, st := incoming.GetString("name")
			if !st.Ok() {
				return st
			}

			out.SetString("previous", oldValue)
			out.SetString("name", newValue)
			return status.OkStatus()
		},
	}

	m := Config{
		onlineConfig:   online,
		Creator:        NewEngineConfig,
		ConfigRegistry: &managerTestRegistry{triggers: []ConfigTrigger{trigger}},
	}

	got, st := m.OnChange(load)
	requireManagerStatusOK(t, st)

	if trigger.updateCalls != 1 {
		t.Fatalf("OnUpdate calls = %d, want 1", trigger.updateCalls)
	}

	requireManagerString(t, got, "previous", "old")
	requireManagerString(t, got, "name", "new")
}

func TestConfigManagerOnChangeTriggerFailure(t *testing.T) {
	online := newManagerTestConfig(t, "online")
	load := newManagerTestConfig(t, "load")

	trigger := &managerTestTrigger{
		onUpdate: func(_, _, _ ConfigCore) status.Status {
			return status.InternalErrorf("update trigger failed")
		},
	}

	m := Config{
		onlineConfig:   online,
		Creator:        NewEngineConfig,
		ConfigRegistry: &managerTestRegistry{triggers: []ConfigTrigger{trigger}},
	}

	got, st := m.OnChange(load)

	requireManagerStatusError(t, st)
	if got != nil {
		t.Fatal("expected nil configuration")
	}
}

// -----------------------------------------------------------------------------
// ConfigTriggers
// -----------------------------------------------------------------------------

func TestConfigManagerConfigTriggers(t *testing.T) {
	trigger := &managerTestTrigger{}

	tests := []struct {
		name     string
		registry ConfigRegistry
		want     []ConfigTrigger
	}{
		{
			name:     "nil registry",
			registry: nil,
			want:     nil,
		},
		{
			name:     "empty registry",
			registry: &managerTestRegistry{},
			want:     nil,
		},
		{
			name: "registered triggers",
			registry: &managerTestRegistry{
				triggers: []ConfigTrigger{trigger},
			},
			want: []ConfigTrigger{trigger},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := Config{
				ConfigRegistry: tt.registry,
			}

			got := m.ConfigTriggers()

			if len(got) != len(tt.want) {
				t.Fatalf("trigger count = %d, want %d", len(got), len(tt.want))
			}

			for i := range got {
				if got[i] != tt.want[i] {
					t.Fatalf("trigger[%d] does not match", i)
				}
			}
		})
	}
}

// -----------------------------------------------------------------------------
// Dump
// -----------------------------------------------------------------------------

func TestConfigManagerDump(t *testing.T) {
	m := Config{}

	conf := newManagerTestConfig(t, "config")
	st := conf.LoadString("name: kumo\n", identity.YamlType)
	requireManagerStatusOK(t, st)

	got, st := m.Dump(conf)
	requireManagerStatusOK(t, st)

	if got == "" {
		t.Fatal("Dump() returned empty content")
	}

	loaded := newManagerTestConfig(t, "loaded")
	st = loaded.LoadString(got, conf.Type())
	requireManagerStatusOK(t, st)

	requireManagerString(t, loaded, "name", "kumo")
}

func TestConfigManagerDumpType(t *testing.T) {
	m := Config{}

	conf := newManagerTestConfig(t, "config")
	conf.SetString("name", "kumo")

	got, st := m.DumpType(conf, identity.JsonType)
	requireManagerStatusOK(t, st)

	if got == "" {
		t.Fatal("DumpType() returned empty content")
	}

	loaded := newManagerTestConfig(t, "loaded")
	st = loaded.LoadString(got, identity.JsonType)
	requireManagerStatusOK(t, st)

	requireManagerString(t, loaded, "name", "kumo")
}

func TestConfigManagerDumpFile(t *testing.T) {
	m := Config{}

	conf := newManagerTestConfig(t, "config")
	st := conf.LoadString("name: kumo\n", identity.YamlType)
	requireManagerStatusOK(t, st)

	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")

	st = m.DumpFile(path, conf)
	requireManagerStatusOK(t, st)

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read dumped config file: %v", err)
	}
	if len(content) == 0 {
		t.Fatal("DumpFile() wrote empty content")
	}
}

func TestConfigManagerDumpFileType(t *testing.T) {
	m := Config{}

	conf := newManagerTestConfig(t, "config")
	conf.SetString("name", "kumo")

	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")

	st := m.DumpFileType(path, conf, identity.JsonType)
	requireManagerStatusOK(t, st)

	// The extension must be changed to match the requested ConfigType.
	jsonPath := filepath.Join(dir, "config.json")

	content, err := os.ReadFile(jsonPath)
	if err != nil {
		t.Fatalf("read dumped JSON file: %v", err)
	}
	if len(content) == 0 {
		t.Fatal("DumpFileType() wrote empty content")
	}
}

func TestConfigManagerDumpFileExact(t *testing.T) {
	m := Config{}

	conf := newManagerTestConfig(t, "config")
	st := conf.LoadString("name: kumo\n", identity.YamlType)
	requireManagerStatusOK(t, st)

	path := filepath.Join(t.TempDir(), "config.data")

	st = m.DumpFileExact(path, conf)
	requireManagerStatusOK(t, st)

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read dumped config file: %v", err)
	}
	if len(content) == 0 {
		t.Fatal("DumpFileExact() wrote empty content")
	}
}

func TestConfigManagerDumpFileExactType(t *testing.T) {
	m := Config{}

	conf := newManagerTestConfig(t, "config")
	conf.SetString("name", "kumo")

	path := filepath.Join(t.TempDir(), "config.data")

	st := m.DumpFileExactType(path, conf, identity.JsonType)
	requireManagerStatusOK(t, st)

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read dumped JSON file: %v", err)
	}
	if len(content) == 0 {
		t.Fatal("DumpFileExactType() wrote empty content")
	}
}

func TestConfigManagerDumpFileTypePreservesExactExtensionType(t *testing.T) {
	m := Config{}

	conf := newManagerTestConfig(t, "config")
	conf.SetString("name", "kumo")

	dir := t.TempDir()
	path := filepath.Join(dir, "config.yml")

	st := m.DumpFileType(path, conf, identity.YmlType)
	requireManagerStatusOK(t, st)

	// yml and yaml are distinct ConfigType values.
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read dumped yml file: %v", err)
	}
	if len(content) == 0 {
		t.Fatal("DumpFileType() wrote empty content")
	}
}

// -----------------------------------------------------------------------------
// SaveConfigFile
// -----------------------------------------------------------------------------

func TestConfigManagerSaveConfigFileValidation(t *testing.T) {
	m := Config{}

	tests := []struct {
		name string
		path string
		conf ConfigCore
	}{
		{
			name: "empty path",
			path: "",
			conf: newManagerTestConfig(t, "config"),
		},
		{
			name: "nil config",
			path: filepath.Join(t.TempDir(), "config.yaml"),
			conf: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			st := m.SaveConfigFile(tt.path, tt.conf)
			requireManagerStatusError(t, st)
		})
	}
}

func TestConfigManagerSaveConfigFile(t *testing.T) {
	m := Config{}

	conf := newManagerTestConfig(t, "config")
	conf.SetString("name", "kumo")

	path := filepath.Join(t.TempDir(), "config.yaml")

	st := m.SaveConfigFile(path, conf)
	requireManagerStatusOK(t, st)

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read saved config file: %v", err)
	}

	loaded := newManagerTestConfig(t, "loaded")
	st = loaded.LoadString(string(content), identity.AutoDetectType)
	requireManagerStatusOK(t, st)

	requireManagerString(t, loaded, "name", "kumo")
}

// -----------------------------------------------------------------------------
// cloneConfig
// -----------------------------------------------------------------------------

func TestCloneConfigNil(t *testing.T) {
	got, st := cloneConfig(nil)

	requireManagerStatusError(t, st)
	if got != nil {
		t.Fatal("expected nil configuration")
	}
}

func TestCloneConfig(t *testing.T) {
	source := newManagerTestConfig(t, "source")
	source.SetString("name", "original")

	got, st := cloneConfig(source)
	requireManagerStatusOK(t, st)

	if got == nil {
		t.Fatal("expected cloned configuration")
	}

	requireManagerString(t, got, "name", "original")

	got.SetString("name", "changed")
	requireManagerString(t, source, "name", "original")
}
