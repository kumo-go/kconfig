package kconfig

import "testing"

type cloneTestMap map[string]any
type cloneTestSlice []any

func TestCloneConfigValueNamedMap(t *testing.T) {
	original := cloneTestMap{
		"name": "original",
		"nested": map[string]any{
			"value": "original",
		},
	}

	cloned, ok := cloneConfigValue(original).(cloneTestMap)
	if !ok {
		t.Fatalf("expected cloneTestMap, got %T", cloneConfigValue(original))
	}

	cloned["name"] = "changed"
	cloned["nested"].(map[string]any)["value"] = "changed"

	if got := original["name"]; got != "original" {
		t.Fatalf("original map was modified: %v", got)
	}
	if got := original["nested"].(map[string]any)["value"]; got != "original" {
		t.Fatalf("original nested map was modified: %v", got)
	}
}

func TestCloneConfigValueNamedSlice(t *testing.T) {
	original := cloneTestSlice{
		"original",
		map[string]any{"value": "original"},
	}

	cloned, ok := cloneConfigValue(original).(cloneTestSlice)
	if !ok {
		t.Fatalf("expected cloneTestSlice, got %T", cloneConfigValue(original))
	}

	cloned[0] = "changed"
	cloned[1].(map[string]any)["value"] = "changed"

	if got := original[0]; got != "original" {
		t.Fatalf("original slice was modified: %v", got)
	}
	if got := original[1].(map[string]any)["value"]; got != "original" {
		t.Fatalf("original nested map was modified: %v", got)
	}
}
