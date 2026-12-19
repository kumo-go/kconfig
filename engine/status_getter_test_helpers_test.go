package engine

import "testing"

func mustGetString(t testing.TB, v *Engine, key string) string {
	t.Helper()
	value, st := v.GetString(key)
	if !st.Ok() {
		t.Fatalf("GetString(%q): %v", key, st)
	}
	return value
}

func mustGetBool(t testing.TB, v *Engine, key string) bool {
	t.Helper()
	value, st := v.GetBool(key)
	if !st.Ok() {
		t.Fatalf("GetBool(%q): %v", key, st)
	}
	return value
}

func mustGetInt(t testing.TB, v *Engine, key string) int {
	t.Helper()
	value, st := v.GetInt(key)
	if !st.Ok() {
		t.Fatalf("GetInt(%q): %v", key, st)
	}
	return value
}

func mustGetFloat64(t testing.TB, v *Engine, key string) float64 {
	t.Helper()
	value, st := v.GetFloat64(key)
	if !st.Ok() {
		t.Fatalf("GetFloat64(%q): %v", key, st)
	}
	return value
}
