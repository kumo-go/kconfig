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

	validate func(*ConfigView, *ConfigView) status.Status
	apply    func(*ConfigView, *ConfigView)

	validateCalls int
	applyCalls    int

	lastValidateOnline *ConfigView
	lastValidateLoad   *ConfigView
	lastApplyOnline    *ConfigView
	lastApplyLoad      *ConfigView
}

func (t *managerTestTrigger) Prefix() string {
	return t.prefix
}

func (t *managerTestTrigger) ChangeValidate(onlineConf, loadConf *ConfigView) status.Status {
	t.validateCalls++
	t.lastValidateOnline = onlineConf
	t.lastValidateLoad = loadConf
	if t.validate != nil {
		return t.validate(onlineConf, loadConf)
	}
	return status.OkStatus()
}

func (t *managerTestTrigger) Apply(onlineConf, loadConf *ConfigView) {
	t.applyCalls++
	t.lastApplyOnline = onlineConf
	t.lastApplyLoad = loadConf
	if t.apply != nil {
		t.apply(onlineConf, loadConf)
	}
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

func requireManagerString(t *testing.T, c interface {
	GetString(string) (string, status.Status)
}, key, want string) {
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

	m := Manager{
		bgConfig:       bg,
		onlineConfig:   online,
		observedConfig: observed,
	}

	requireManagerString(t, m.Background(), "name", "background")
	requireManagerString(t, m.Online(), "name", "online")
	requireManagerString(t, m.Observed(), "name", "observed")

	// Accessors are read-only views of the same configuration.
	bgView := m.Background()
	onlineView := m.Online()
	observedView := m.Observed()

	bg.SetString("name", "changed-background")
	online.SetString("name", "changed-online")
	observed.SetString("name", "changed-observed")

	requireManagerString(t, bgView, "name", "changed-background")
	requireManagerString(t, onlineView, "name", "changed-online")
	requireManagerString(t, observedView, "name", "changed-observed")
}

func TestConfigManagerConfigAccessorsNil(t *testing.T) {
	m := Manager{}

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

// -----------------------------------------------------------------------------
// LoadLocalFile
// -----------------------------------------------------------------------------

func TestConfigManagerLoadLocalFileValidation(t *testing.T) {
	tests := []struct {
		name    string
		manager *Manager
		path    string
	}{
		{
			name: "empty path",
			manager: &Manager{
				Creator: NewEngineConfig,
			},
			path: "",
		},
		{
			name:    "nil creator",
			manager: &Manager{},
			path:    "config.yaml",
		},
		{
			name: "nil config creator result",
			manager: &Manager{
				Creator: func(string) ConfigCore {
					return nil
				},
			},
			path: "config.yaml",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			st := tt.manager.LoadLocalFile(tt.path)

			requireManagerStatusError(t, st)
		})
	}
}

func TestConfigManagerLoadLocalFileLoadFailure(t *testing.T) {
	m := Manager{
		Creator: NewEngineConfig,
	}

	st := m.LoadLocalFile(
		filepath.Join(t.TempDir(), "missing.yaml"),
	)

	requireManagerStatusError(t, st)
	if m.Online() != nil {
		t.Fatal("Online() should not be updated")
	}
}

func TestConfigManagerLoadLocalFileInitialLoad(t *testing.T) {
	path := writeManagerTestConfig(t, "name: initial\n")

	m := Manager{
		bgName:     "background",
		onlineName: "online",
		Creator:    NewEngineConfig,
	}

	st := m.LoadLocalFile(path)
	requireManagerStatusOK(t, st)

	got := m.Online()
	if got == nil {
		t.Fatal("expected configuration")
	}

	requireManagerString(t, got, "name", "initial")

	if m.Observed() == nil {
		t.Fatal("Observed() was not updated")
	}
}

func TestConfigManagerLoadLocalFileUsesOnLoad(t *testing.T) {
	path := writeManagerTestConfig(t, "name: initial\n")

	trigger := &managerTestTrigger{
		prefix: "name",
		validate: func(online, load *ConfigView) status.Status {
			if online != nil {
				t.Fatal("initial load should pass a nil online configuration")
			}
			_, st := load.GetString("name")
			return st
		},
		apply: func(online, load *ConfigView) {
			if online != nil {
				t.Fatal("initial load should pass a nil online configuration")
			}
			requireManagerString(t, load, "name", "initial")
		},
	}

	m := Manager{
		bgName:         "background",
		onlineName:     "online",
		bgConfig:       NewEngineConfig("background"),
		Creator:        NewEngineConfig,
		ConfigRegistry: &managerTestRegistry{triggers: []ConfigTrigger{trigger}},
	}

	st := m.LoadLocalFile(path)
	requireManagerStatusOK(t, st)

	if trigger.validateCalls != 1 {
		t.Fatalf("ChangeValidate calls = %d, want 1", trigger.validateCalls)
	}

	if trigger.applyCalls != 1 {
		t.Fatalf("Apply calls = %d, want 1", trigger.applyCalls)
	}

	requireManagerString(t, m.Online(), "name", "initial")
}

func TestConfigManagerLoadLocalFileUsesOnChange(t *testing.T) {
	path := writeManagerTestConfig(t, "name: first\n")

	trigger := &managerTestTrigger{
		prefix: "name",
		validate: func(online, load *ConfigView) status.Status {
			if online == nil {
				_, st := load.GetString("name")
				return st
			}

			if _, st := online.GetString("name"); !st.Ok() {
				return st
			}
			_, st := load.GetString("name")
			return st
		},
		apply: func(online, load *ConfigView) {
			if online == nil {
				requireManagerString(t, load, "name", "first")
				return
			}

			requireManagerString(t, online, "name", "first")
			requireManagerString(t, load, "name", "second")
		},
	}

	m := Manager{
		bgName:         "background",
		onlineName:     "online",
		bgConfig:       NewEngineConfig("background"),
		Creator:        NewEngineConfig,
		ConfigRegistry: &managerTestRegistry{triggers: []ConfigTrigger{trigger}},
	}

	// Initial load.
	st := m.LoadLocalFile(path)
	requireManagerStatusOK(t, st)
	requireManagerString(t, m.Online(), "name", "first")

	if trigger.validateCalls != 1 || trigger.applyCalls != 1 {
		t.Fatalf("initial load calls validate=%d apply=%d, want 1 and 1",
			trigger.validateCalls, trigger.applyCalls)
	}

	trigger.apply = func(online, load *ConfigView) {
		requireManagerString(t, online, "name", "first")
		requireManagerString(t, load, "name", "second")
	}

	// Subsequent updates must go through ReceiveItem.
	st = m.ReceiveItem(observe.Item{
		Standard:  m.observer.Standard(),
		NewConfig: "name: second\n",
	})
	requireManagerStatusOK(t, st)

	if trigger.validateCalls != 2 {
		t.Fatalf("ChangeValidate calls = %d, want 2", trigger.validateCalls)
	}

	if trigger.applyCalls != 2 {
		t.Fatalf("Apply calls = %d, want 2", trigger.applyCalls)
	}

	requireManagerString(t, m.Online(), "name", "second")

	secondPath := writeManagerTestConfig(t, "name: third\n")

	trigger.apply = func(online, load *ConfigView) {
		requireManagerString(t, online, "name", "second")
		requireManagerString(t, load, "name", "third")
	}

	st = m.LoadLocalFile(secondPath)
	requireManagerStatusOK(t, st)

	if trigger.validateCalls != 3 {
		t.Fatalf("ChangeValidate calls = %d, want 3", trigger.validateCalls)
	}
	if trigger.applyCalls != 3 {
		t.Fatalf("Apply calls = %d, want 3", trigger.applyCalls)
	}
	requireManagerString(t, m.Online(), "name", "third")

	st = m.LoadLocalFile(secondPath)
	requireManagerStatusOK(t, st)
	if trigger.applyCalls != 3 {
		t.Fatalf("Apply calls = %d, want 3 after unchanged reload", trigger.applyCalls)
	}
}

func TestConfigManagerLoadLocalFileTriggerFailure(t *testing.T) {
	path := writeManagerTestConfig(t, "name: initial\n")

	expectedFailure := status.InternalErrorf("trigger failed")

	trigger := &managerTestTrigger{
		prefix: "name",
		validate: func(_, _ *ConfigView) status.Status {
			return expectedFailure
		},
	}

	m := Manager{
		bgName:         "background",
		onlineName:     "online",
		bgConfig:       NewEngineConfig("background"),
		Creator:        NewEngineConfig,
		ConfigRegistry: &managerTestRegistry{triggers: []ConfigTrigger{trigger}},
	}

	st := m.LoadLocalFile(path)

	requireManagerStatusError(t, st)

	if trigger.applyCalls != 0 {
		t.Fatalf("Apply calls = %d, want 0 after validation failure", trigger.applyCalls)
	}

	if m.Online() != nil {
		t.Fatal("Online() should not be updated after trigger failure")
	}
}

func TestConfigManagerLoadLocalFileNilTrigger(t *testing.T) {
	path := writeManagerTestConfig(t, "name: initial\n")

	trigger := &managerTestTrigger{
		prefix: "name",
		apply: func(_, load *ConfigView) {
			requireManagerString(t, load, "name", "initial")
		},
	}

	m := Manager{
		bgName:     "background",
		onlineName: "online",
		bgConfig:   NewEngineConfig("background"),
		Creator:    NewEngineConfig,
		ConfigRegistry: &managerTestRegistry{
			triggers: []ConfigTrigger{nil, trigger},
		},
	}

	st := m.LoadLocalFile(path)
	requireManagerStatusOK(t, st)

	if trigger.validateCalls != 1 {
		t.Fatalf("ChangeValidate calls = %d, want 1", trigger.validateCalls)
	}
	if trigger.applyCalls != 1 {
		t.Fatalf("Apply calls = %d, want 1", trigger.applyCalls)
	}

	requireManagerString(t, m.Online(), "name", "initial")
}

func TestConfigManagerLoadLocalFileCreatorReturnsNil(t *testing.T) {
	path := writeManagerTestConfig(t, "name: initial\n")

	m := Manager{
		bgName:     "background",
		onlineName: "online",
		bgConfig:   NewEngineConfig("background"),
		Creator: func(string) ConfigCore {
			return nil
		},
		ConfigRegistry: &managerTestRegistry{
			triggers: []ConfigTrigger{
				&managerTestTrigger{prefix: "name"},
			},
		},
	}

	st := m.LoadLocalFile(path)

	requireManagerStatusError(t, st)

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

	m := Manager{
		Creator: NewEngineConfig,
	}

	got, st := m.OnLoad(source)
	requireManagerStatusOK(t, st)

	if got != source {
		t.Fatal("OnLoad should return the loaded configuration")
	}

	requireManagerString(t, got, "name", "original")
}

func TestConfigManagerOnLoadTriggerFailure(t *testing.T) {
	source := newManagerTestConfig(t, "source")
	source.SetString("name", "original")
	expectedFailure := status.InternalErrorf("load trigger failed")

	trigger := &managerTestTrigger{
		prefix: "name",
		validate: func(_, _ *ConfigView) status.Status {
			return expectedFailure
		},
	}

	m := Manager{
		bgConfig:       newManagerTestConfig(t, "background"),
		Creator:        NewEngineConfig,
		ConfigRegistry: &managerTestRegistry{triggers: []ConfigTrigger{trigger}},
	}

	got, st := m.OnLoad(source)

	requireManagerStatusError(t, st)
	if got != nil {
		t.Fatal("expected nil configuration")
	}
	if trigger.applyCalls != 0 {
		t.Fatalf("Apply calls = %d, want 0", trigger.applyCalls)
	}
}

func TestConfigManagerOnChangeWithoutTriggers(t *testing.T) {
	source := newManagerTestConfig(t, "source")
	source.SetString("name", "original")

	m := Manager{
		Creator: NewEngineConfig,
	}

	got, st := m.OnChange(source)
	requireManagerStatusOK(t, st)

	if got != source {
		t.Fatal("OnChange should return the loaded configuration")
	}

	requireManagerString(t, got, "name", "original")
}

func TestConfigManagerOnChangeTrigger(t *testing.T) {
	online := newManagerTestConfig(t, "online")
	online.SetString("name", "old")

	load := newManagerTestConfig(t, "load")
	load.SetString("name", "new")

	trigger := &managerTestTrigger{
		prefix: "name",
		validate: func(current, incoming *ConfigView) status.Status {
			if _, st := current.GetString("name"); !st.Ok() {
				return st
			}
			_, st := incoming.GetString("name")
			return st
		},
		apply: func(current, incoming *ConfigView) {
			requireManagerString(t, current, "name", "old")
			requireManagerString(t, incoming, "name", "new")
		},
	}

	m := Manager{
		onlineConfig:   online,
		Creator:        NewEngineConfig,
		ConfigRegistry: &managerTestRegistry{triggers: []ConfigTrigger{trigger}},
	}

	got, st := m.OnChange(load)
	requireManagerStatusOK(t, st)

	if trigger.validateCalls != 1 {
		t.Fatalf("ChangeValidate calls = %d, want 1", trigger.validateCalls)
	}
	if trigger.applyCalls != 1 {
		t.Fatalf("Apply calls = %d, want 1", trigger.applyCalls)
	}

	if got != load {
		t.Fatal("OnChange should return the loaded configuration")
	}
	requireManagerString(t, got, "name", "new")
}

func TestConfigManagerOnChangeTriggerFailure(t *testing.T) {
	online := newManagerTestConfig(t, "online")
	online.SetString("name", "old")
	load := newManagerTestConfig(t, "load")
	load.SetString("name", "new")

	trigger := &managerTestTrigger{
		prefix: "name",
		validate: func(_, _ *ConfigView) status.Status {
			return status.InternalErrorf("update trigger failed")
		},
	}

	m := Manager{
		onlineConfig:   online,
		Creator:        NewEngineConfig,
		ConfigRegistry: &managerTestRegistry{triggers: []ConfigTrigger{trigger}},
	}

	got, st := m.OnChange(load)

	requireManagerStatusError(t, st)
	if got != nil {
		t.Fatal("expected nil configuration")
	}
	if trigger.applyCalls != 0 {
		t.Fatalf("Apply calls = %d, want 0", trigger.applyCalls)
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
			m := Manager{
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
// ConfigTrigger execution flow
// -----------------------------------------------------------------------------

type triggerEvent struct {
	phase  string
	prefix string
}

func newTriggerFlowManager(triggers ...ConfigTrigger) *Manager {
	return &Manager{
		bgName:         "background",
		onlineName:     "online",
		bgConfig:       NewEngineConfig("background"),
		Creator:        NewEngineConfig,
		ConfigRegistry: &managerTestRegistry{triggers: triggers},
	}
}

func TestConfigTriggerInitialLoadValidateThenApply(t *testing.T) {
	var events []triggerEvent
	var onlineDuringApply ConfigCore
	var observedDuringApply ConfigCore

	first := &managerTestTrigger{prefix: "app"}
	second := &managerTestTrigger{prefix: "db"}

	m := newTriggerFlowManager(first, second)

	first.validate = func(online, load *ConfigView) status.Status {
		events = append(events, triggerEvent{phase: "validate", prefix: "app"})
		if online != nil {
			t.Fatal("initial load should pass nil online configuration to ChangeValidate")
		}
		requireManagerString(t, load, "app.name", "kumo")
		return status.OkStatus()
	}
	second.validate = func(online, load *ConfigView) status.Status {
		events = append(events, triggerEvent{phase: "validate", prefix: "db"})
		if first.applyCalls != 0 || second.applyCalls != 0 {
			t.Fatal("Apply ran before all triggers were validated")
		}
		if online != nil {
			t.Fatal("initial load should pass nil online configuration to ChangeValidate")
		}
		requireManagerString(t, load, "db.host", "localhost")
		return status.OkStatus()
	}
	first.apply = func(_, load *ConfigView) {
		events = append(events, triggerEvent{phase: "apply", prefix: "app"})
		onlineDuringApply = m.onlineConfig
		observedDuringApply = m.observedConfig
		requireManagerString(t, load, "app.name", "kumo")
	}
	second.apply = func(_, load *ConfigView) {
		events = append(events, triggerEvent{phase: "apply", prefix: "db"})
		if m.onlineConfig != nil {
			t.Fatal("onlineConfig was updated before all Apply calls completed")
		}
		if m.observedConfig != nil {
			t.Fatal("observedConfig was updated before all Apply calls completed")
		}
		requireManagerString(t, load, "db.host", "localhost")
	}

	st := m.LoadString("app:\n  name: kumo\ndb:\n  host: localhost\n", identity.YamlType)
	requireManagerStatusOK(t, st)

	want := []triggerEvent{
		{phase: "validate", prefix: "app"},
		{phase: "validate", prefix: "db"},
		{phase: "apply", prefix: "app"},
		{phase: "apply", prefix: "db"},
	}
	if len(events) != len(want) {
		t.Fatalf("events = %#v, want %#v", events, want)
	}
	for i := range want {
		if events[i] != want[i] {
			t.Fatalf("event[%d] = %#v, want %#v", i, events[i], want[i])
		}
	}

	if onlineDuringApply != nil {
		t.Fatal("onlineConfig should be unset while Apply is executing on initial load")
	}
	if observedDuringApply != nil {
		t.Fatal("observedConfig should be unset while Apply is executing on initial load")
	}

	if m.onlineConfig == nil || m.observedConfig == nil {
		t.Fatal("onlineConfig and observedConfig should be updated after Apply completes")
	}
	requireManagerString(t, m.Online(), "app.name", "kumo")
	requireManagerString(t, m.Observed(), "db.host", "localhost")
}

func TestConfigTriggerChangeValidateThenApply(t *testing.T) {
	var events []triggerEvent

	trigger := &managerTestTrigger{prefix: "app"}
	m := newTriggerFlowManager(trigger)

	st := m.LoadString("app:\n  name: first\n", identity.YamlType)
	requireManagerStatusOK(t, st)

	previousOnline := m.onlineConfig
	previousObserved := m.observedConfig

	trigger.validate = func(online, load *ConfigView) status.Status {
		events = append(events, triggerEvent{phase: "validate", prefix: "app"})
		if trigger.applyCalls != 1 {
			t.Fatalf("Apply calls before change validation = %d, want 1 from initial load", trigger.applyCalls)
		}
		requireManagerString(t, online, "app.name", "first")
		requireManagerString(t, load, "app.name", "second")
		return status.OkStatus()
	}
	trigger.apply = func(online, load *ConfigView) {
		events = append(events, triggerEvent{phase: "apply", prefix: "app"})
		if m.onlineConfig != previousOnline {
			t.Fatal("onlineConfig changed while Apply was executing")
		}
		if m.observedConfig != previousObserved {
			t.Fatal("observedConfig changed while Apply was executing")
		}
		requireManagerString(t, online, "app.name", "first")
		requireManagerString(t, load, "app.name", "second")
	}

	st = m.ReceiveItem(observe.Item{
		Standard:  m.observer.Standard(),
		NewConfig: "app:\n  name: second\n",
	})
	requireManagerStatusOK(t, st)

	want := []triggerEvent{
		{phase: "validate", prefix: "app"},
		{phase: "apply", prefix: "app"},
	}
	if len(events) != len(want) {
		t.Fatalf("events = %#v, want %#v", events, want)
	}
	for i := range want {
		if events[i] != want[i] {
			t.Fatalf("event[%d] = %#v, want %#v", i, events[i], want[i])
		}
	}

	if m.onlineConfig == previousOnline {
		t.Fatal("onlineConfig was not updated after Apply completed")
	}
	if m.observedConfig == previousObserved {
		t.Fatal("observedConfig was not updated after Apply completed")
	}
	requireManagerString(t, m.Online(), "app.name", "second")
	requireManagerString(t, m.Observed(), "app.name", "second")
}

func TestConfigTriggerValidationFailureSkipsApply(t *testing.T) {
	first := &managerTestTrigger{prefix: "app"}
	second := &managerTestTrigger{
		prefix: "db",
		validate: func(_, _ *ConfigView) status.Status {
			return status.InternalErrorf("invalid database configuration")
		},
	}
	third := &managerTestTrigger{prefix: "app"}

	m := newTriggerFlowManager(first, second, third)

	st := m.LoadString("app:\n  name: kumo\ndb:\n  host: localhost\n", identity.YamlType)
	requireManagerStatusError(t, st)

	if first.validateCalls != 1 {
		t.Fatalf("first ChangeValidate calls = %d, want 1", first.validateCalls)
	}
	if second.validateCalls != 1 {
		t.Fatalf("second ChangeValidate calls = %d, want 1", second.validateCalls)
	}
	if third.validateCalls != 0 {
		t.Fatalf("third ChangeValidate calls = %d, want 0 after abort", third.validateCalls)
	}
	if first.applyCalls != 0 || second.applyCalls != 0 || third.applyCalls != 0 {
		t.Fatalf("Apply calls = %d/%d/%d, want 0/0/0",
			first.applyCalls, second.applyCalls, third.applyCalls)
	}
	if m.onlineConfig != nil || m.observedConfig != nil {
		t.Fatal("configuration state should remain unset after initial validation failure")
	}
}

func TestConfigTriggerValidationAndApplyOrder(t *testing.T) {
	var events []string

	makeTrigger := func(prefix string) *managerTestTrigger {
		return &managerTestTrigger{
			prefix: prefix,
			validate: func(_, _ *ConfigView) status.Status {
				events = append(events, "validate:"+prefix)
				return status.OkStatus()
			},
			apply: func(_, _ *ConfigView) {
				events = append(events, "apply:"+prefix)
			},
		}
	}

	m := newTriggerFlowManager(
		makeTrigger("app"),
		makeTrigger("db"),
		makeTrigger("log"),
	)

	st := m.LoadString("app: 1\ndb: 2\nlog: 3\n", identity.YamlType)
	requireManagerStatusOK(t, st)

	want := []string{
		"validate:app",
		"validate:db",
		"validate:log",
		"apply:app",
		"apply:db",
		"apply:log",
	}
	if len(events) != len(want) {
		t.Fatalf("events = %v, want %v", events, want)
	}
	for i := range want {
		if events[i] != want[i] {
			t.Fatalf("event[%d] = %q, want %q", i, events[i], want[i])
		}
	}
}

func TestConfigTriggerRegisteredTriggersAreCalled(t *testing.T) {
	app := &managerTestTrigger{prefix: "app"}
	db := &managerTestTrigger{prefix: "db"}
	cache := &managerTestTrigger{prefix: "cache"}

	m := newTriggerFlowManager(app, db, cache)

	st := m.LoadString("app:\n  name: kumo\ndb:\n  host: localhost\n", identity.YamlType)
	requireManagerStatusOK(t, st)

	if app.applyCalls != 1 || db.applyCalls != 1 || cache.applyCalls != 1 {
		t.Fatalf("initial Apply calls = %d/%d/%d, want 1/1/1",
			app.applyCalls, db.applyCalls, cache.applyCalls)
	}

	st = m.ReceiveItem(observe.Item{
		Standard:  m.observer.Standard(),
		NewConfig: "app:\n  name: kumo\ndb:\n  host: db.internal\n",
	})
	requireManagerStatusOK(t, st)

	if app.validateCalls != 2 || app.applyCalls != 2 {
		t.Fatalf("app trigger calls validate=%d apply=%d, want 2/2",
			app.validateCalls, app.applyCalls)
	}
	if db.validateCalls != 2 || db.applyCalls != 2 {
		t.Fatalf("db trigger calls validate=%d apply=%d, want 2/2",
			db.validateCalls, db.applyCalls)
	}
	if cache.validateCalls != 2 || cache.applyCalls != 2 {
		t.Fatalf("cache trigger calls validate=%d apply=%d, want 2/2",
			cache.validateCalls, cache.applyCalls)
	}
}

func TestConfigTriggerNoRegisteredTriggers(t *testing.T) {
	m := newTriggerFlowManager()

	st := m.LoadString("app:\n  name: kumo\n", identity.YamlType)
	requireManagerStatusOK(t, st)
	requireManagerString(t, m.Online(), "app.name", "kumo")

	st = m.ReceiveItem(observe.Item{
		Standard:  m.observer.Standard(),
		NewConfig: "app:\n  name: other\n",
	})
	requireManagerStatusOK(t, st)
	requireManagerString(t, m.Online(), "app.name", "other")
}

func TestConfigTriggerValidationFailureKeepsPublishedState(t *testing.T) {
	trigger := &managerTestTrigger{prefix: "app"}
	m := newTriggerFlowManager(trigger)

	st := m.LoadString("app:\n  name: first\n", identity.YamlType)
	requireManagerStatusOK(t, st)

	previousOnline := m.onlineConfig
	previousObserved := m.observedConfig

	trigger.validate = func(_, _ *ConfigView) status.Status {
		return status.InternalErrorf("rejected change")
	}

	st = m.ReceiveItem(observe.Item{
		Standard:  m.observer.Standard(),
		NewConfig: "app:\n  name: second\n",
	})
	requireManagerStatusError(t, st)

	if trigger.applyCalls != 1 {
		t.Fatalf("Apply calls = %d, want 1 from the successful initial load", trigger.applyCalls)
	}
	if m.onlineConfig != previousOnline {
		t.Fatal("onlineConfig changed after validation failure")
	}
	if m.observedConfig != previousObserved {
		t.Fatal("observedConfig changed after validation failure")
	}
	requireManagerString(t, m.Online(), "app.name", "first")
	requireManagerString(t, m.Observed(), "app.name", "first")
}

func TestConfigTriggerSharedLoadAndChangeFlow(t *testing.T) {
	var loadEvents []string
	var changeEvents []string
	recording := false

	makeTrigger := func(prefix string) *managerTestTrigger {
		return &managerTestTrigger{
			prefix: prefix,
			validate: func(online, load *ConfigView) status.Status {
				if recording {
					changeEvents = append(changeEvents, "validate:"+prefix)
					if online == nil {
						t.Fatal("configuration change should pass the current online configuration")
					}
				} else {
					loadEvents = append(loadEvents, "validate:"+prefix)
					if online != nil {
						t.Fatal("initial load should pass a nil online configuration")
					}
				}
				if load == nil {
					t.Fatal("load configuration is nil")
				}
				return status.OkStatus()
			},
			apply: func(online, load *ConfigView) {
				if recording {
					changeEvents = append(changeEvents, "apply:"+prefix)
					if online == nil {
						t.Fatal("configuration change should pass the current online configuration")
					}
				} else {
					loadEvents = append(loadEvents, "apply:"+prefix)
					if online != nil {
						t.Fatal("initial load should pass a nil online configuration")
					}
				}
				if load == nil {
					t.Fatal("load configuration is nil")
				}
			},
		}
	}

	m := newTriggerFlowManager(makeTrigger("app"), makeTrigger("db"))

	st := m.LoadString("app: 1\ndb: 2\n", identity.YamlType)
	requireManagerStatusOK(t, st)

	recording = true
	st = m.ReceiveItem(observe.Item{
		Standard:  m.observer.Standard(),
		NewConfig: "app: 3\ndb: 4\n",
	})
	requireManagerStatusOK(t, st)

	want := []string{
		"validate:app",
		"validate:db",
		"apply:app",
		"apply:db",
	}
	if len(loadEvents) != len(want) || len(changeEvents) != len(want) {
		t.Fatalf("load events = %v, change events = %v, want %v", loadEvents, changeEvents, want)
	}
	for i := range want {
		if loadEvents[i] != want[i] {
			t.Fatalf("load event[%d] = %q, want %q", i, loadEvents[i], want[i])
		}
		if changeEvents[i] != want[i] {
			t.Fatalf("change event[%d] = %q, want %q", i, changeEvents[i], want[i])
		}
	}
}

// -----------------------------------------------------------------------------
// Dump
// -----------------------------------------------------------------------------

func TestConfigManagerDump(t *testing.T) {
	m := Manager{}

	conf := newManagerTestConfig(t, "config")
	st := conf.LoadString("name: kumo\n", identity.YamlType)
	requireManagerStatusOK(t, st)

	got, st := m.Dump(conf.View())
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
	m := Manager{}

	conf := newManagerTestConfig(t, "config")
	conf.SetString("name", "kumo")

	got, st := m.DumpType(conf.View(), identity.JsonType)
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
	m := Manager{}

	conf := newManagerTestConfig(t, "config")
	st := conf.LoadString("name: kumo\n", identity.YamlType)
	requireManagerStatusOK(t, st)

	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")

	st = m.DumpFile(path, conf.View())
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
	m := Manager{}

	conf := newManagerTestConfig(t, "config")
	conf.SetString("name", "kumo")

	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")

	st := m.DumpFileType(path, conf.View(), identity.JsonType)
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
	m := Manager{}

	conf := newManagerTestConfig(t, "config")
	st := conf.LoadString("name: kumo\n", identity.YamlType)
	requireManagerStatusOK(t, st)

	path := filepath.Join(t.TempDir(), "config.data")

	st = m.DumpFileExact(path, conf.View())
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
	m := Manager{}

	conf := newManagerTestConfig(t, "config")
	conf.SetString("name", "kumo")

	path := filepath.Join(t.TempDir(), "config.data")

	st := m.DumpFileExactType(path, conf.View(), identity.JsonType)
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
	m := Manager{}

	conf := newManagerTestConfig(t, "config")
	conf.SetString("name", "kumo")

	dir := t.TempDir()
	path := filepath.Join(dir, "config.yml")

	st := m.DumpFileType(path, conf.View(), identity.YmlType)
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
	m := Manager{}

	tests := []struct {
		name string
		path string
		conf *ConfigView
	}{
		{
			name: "empty path",
			path: "",
			conf: newManagerTestConfig(t, "config").View(),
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
	m := Manager{}

	conf := newManagerTestConfig(t, "config")
	conf.SetString("name", "kumo")

	path := filepath.Join(t.TempDir(), "config.yaml")

	st := m.SaveConfigFile(path, conf.View())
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

func TestLoadStringBackgroundKeepsEnvSettings(t *testing.T) {
	m := NewManager("background", "online")

	t.Setenv("KCONFIG_BG_PORT", "9090")
	if st := m.BindEnv("port", "KCONFIG_BG_PORT"); !st.Ok() {
		t.Fatalf("BindEnv: %v", st)
	}

	before := m.background()
	st := m.LoadStringBackground("name: kumo\n", identity.YamlType)
	requireManagerStatusOK(t, st)

	if m.background() != before {
		t.Fatal("LoadStringBackground replaced the background configuration")
	}

	requireManagerString(t, m.Background(), "name", "kumo")
	requireManagerString(t, m.Background(), "port", "9090")
}
