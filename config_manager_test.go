package kconfig

import (
	"os"
	"path/filepath"
	"reflect"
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

	onLoad   func(Config, Config, Config) status.Status
	onUpdate func(Config, Config, Config) status.Status

	loadCalls   int
	updateCalls int
}

func (t *managerTestTrigger) Prefix() string {
	return t.prefix
}

func (t *managerTestTrigger) OnLoad(bg, load, out Config) status.Status {
	t.loadCalls++
	if t.onLoad != nil {
		return t.onLoad(bg, load, out)
	}
	return status.OkStatus()
}

func (t *managerTestTrigger) OnUpdate(online, load, out Config) status.Status {
	t.updateCalls++
	if t.onUpdate != nil {
		return t.onUpdate(online, load, out)
	}
	return status.OkStatus()
}

func newManagerTestConfig(t *testing.T, name string) Config {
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

func requireManagerString(t *testing.T, c Config, key, want string) {
	t.Helper()

	got, st := c.GetString(key)
	if !st.Ok() {
		t.Fatalf("GetString(%q) failed: %v", key, st)
	}
	if got != want {
		t.Fatalf("GetString(%q) = %q, want %q", key, got, want)
	}
}

// -----------------------------------------------------------------------------
// LoadLocalFile
// -----------------------------------------------------------------------------

func TestConfigManagerLoadLocalFileValidation(t *testing.T) {
	tests := []struct {
		name    string
		manager *ConfigManager
		path    string
	}{
		{
			name: "empty path",
			manager: &ConfigManager{
				Creator: NewEngineConfig,
			},
			path: "",
		},
		{
			name:    "nil creator",
			manager: &ConfigManager{},
			path:    "config.yaml",
		},
		{
			name: "nil config creator result",
			manager: &ConfigManager{
				Creator: func(string) Config {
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
	m := ConfigManager{
		Creator: NewEngineConfig,
	}

	got, st := m.LoadLocalFile(
		filepath.Join(t.TempDir(), "missing.yaml"),
	)

	requireManagerStatusError(t, st)
	if got != nil {
		t.Fatal("expected nil configuration")
	}
	if m.OnlineConfig != nil {
		t.Fatal("OnlineConfig should not be updated")
	}
}

func TestConfigManagerLoadLocalFileInitialLoad(t *testing.T) {
	path := writeManagerTestConfig(t, "name: initial\n")

	m := ConfigManager{
		Creator: NewEngineConfig,
	}

	got, st := m.LoadLocalFile(path)
	requireManagerStatusOK(t, st)

	if got == nil {
		t.Fatal("expected configuration")
	}

	requireManagerString(t, got, "name", "initial")

	if m.OnlineConfig == nil {
		t.Fatal("OnlineConfig was not updated")
	}

	if m.ObservedConfig == nil {
		t.Fatal("ObservedConfig was not updated")
	}

	// Without triggers, the result should be an independent clone.
	if reflect.ValueOf(got).Pointer() ==
		reflect.ValueOf(m.ObservedConfig).Pointer() {
		t.Fatal("result should not be the observed configuration")
	}
}

func TestConfigManagerLoadLocalFileUsesOnLoad(t *testing.T) {
	path := writeManagerTestConfig(t, "name: initial\n")

	trigger := &managerTestTrigger{
		prefix: "test",
		onLoad: func(bg, load, out Config) status.Status {
			value, st := load.GetString("name")
			if !st.Ok() {
				return st
			}

			out.SetString("processed", value)
			return status.OkStatus()
		},
	}

	m := ConfigManager{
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
		onLoad: func(_, load, out Config) status.Status {
			value, st := load.GetString("name")
			if !st.Ok() {
				return st
			}
			out.SetString("processed", value)
			return status.OkStatus()
		},
		onUpdate: func(online, load, out Config) status.Status {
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

	m := ConfigManager{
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

	got = m.OnlineConfig

	if trigger.loadCalls != 1 {
		t.Fatalf("OnLoad calls = %d, want 1", trigger.loadCalls)
	}

	if trigger.updateCalls != 1 {
		t.Fatalf("OnUpdate calls = %d, want 1", trigger.updateCalls)
	}

	requireManagerString(t, got, "previous", "first")
	requireManagerString(t, got, "processed", "second")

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
		onLoad: func(_, _, _ Config) status.Status {
			return expectedFailure
		},
	}

	m := ConfigManager{
		Creator:        NewEngineConfig,
		ConfigRegistry: &managerTestRegistry{triggers: []ConfigTrigger{trigger}},
	}

	got, st := m.LoadLocalFile(path)

	requireManagerStatusError(t, st)
	if got != nil {
		t.Fatal("expected nil configuration")
	}

	if m.OnlineConfig != nil {
		t.Fatal("OnlineConfig should not be updated after trigger failure")
	}
}

func TestConfigManagerLoadLocalFileNilTrigger(t *testing.T) {
	path := writeManagerTestConfig(t, "name: initial\n")

	trigger := &managerTestTrigger{
		onLoad: func(_, load, out Config) status.Status {
			value, st := load.GetString("name")
			if !st.Ok() {
				return st
			}
			out.SetString("name", value)
			return status.OkStatus()
		},
	}

	m := ConfigManager{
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
	m := ConfigManager{
		Creator: func(name string) Config {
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

	if m.OnlineConfig != nil {
		t.Fatal("OnlineConfig should not be updated")
	}
}

// -----------------------------------------------------------------------------
// OnLoad / OnChange
// -----------------------------------------------------------------------------

func TestConfigManagerOnLoadWithoutTriggers(t *testing.T) {
	source := newManagerTestConfig(t, "source")
	source.SetString("name", "original")

	m := ConfigManager{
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

	m := ConfigManager{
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

	m := ConfigManager{
		Creator: func(string) Config {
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
		onLoad: func(_, _, _ Config) status.Status {
			return expectedFailure
		},
	}

	m := ConfigManager{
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

	m := ConfigManager{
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
		onUpdate: func(current, incoming, out Config) status.Status {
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

	m := ConfigManager{
		OnlineConfig:   online,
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
		onUpdate: func(_, _, _ Config) status.Status {
			return status.InternalErrorf("update trigger failed")
		},
	}

	m := ConfigManager{
		OnlineConfig:   online,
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
			m := ConfigManager{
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
// SaveConfigFile
// -----------------------------------------------------------------------------

func TestConfigManagerSaveConfigFileValidation(t *testing.T) {
	m := ConfigManager{}

	tests := []struct {
		name string
		path string
		conf Config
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
	m := ConfigManager{}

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
