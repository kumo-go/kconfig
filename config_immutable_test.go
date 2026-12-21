package kconfig

import (
	"path/filepath"
	"testing"
)

func TestBackgroundFrozenAfterLoad(t *testing.T) {
	prev := GConfigOption
	GConfigOption.ImmutablePanic = false
	t.Cleanup(func() { GConfigOption = prev })

	path := writeManagerTestConfig(t, "name: initial\n")
	m := NewManager("background", "online")

	writer, st := m.BackgroundWriter()
	requireManagerStatusOK(t, st)

	st = m.LoadLocalFile(path)
	requireManagerStatusOK(t, st)

	_, st = m.BackgroundWriter()
	requireManagerStatusError(t, st)

	st = writer.SetString("name", "changed")
	if st.Ok() || !st.IsFailedPreconditionError() {
		t.Fatalf("expected FailedPrecondition, got: %v", st)
	}

	cloned := m.Background().Clone()
	st = cloned.SetString("name", "copy")
	requireManagerStatusOK(t, st)
}

func TestBackgroundFrozenSetPanics(t *testing.T) {
	prev := GConfigOption
	GConfigOption.ImmutablePanic = true
	t.Cleanup(func() { GConfigOption = prev })

	path := writeManagerTestConfig(t, "name: initial\n")
	m := NewManager("background", "online")

	writer, st := m.BackgroundWriter()
	requireManagerStatusOK(t, st)

	st = m.LoadLocalFile(path)
	requireManagerStatusOK(t, st)

	defer func() {
		recovered := recover()
		if recovered == nil {
			t.Fatal("expected panic")
		}
	}()

	_ = writer.SetString("name", "changed")
}

func TestBackgroundStaysMutableAfterFailedLoad(t *testing.T) {
	prev := GConfigOption
	GConfigOption.ImmutablePanic = true
	t.Cleanup(func() { GConfigOption = prev })

	m := NewManager("background", "online")

	st := m.LoadLocalFile(filepath.Join(t.TempDir(), "missing.yaml"))
	requireManagerStatusError(t, st)

	writer, st := m.BackgroundWriter()
	requireManagerStatusOK(t, st)

	st = writer.SetString("name", "still-writable")
	requireManagerStatusOK(t, st)
}
