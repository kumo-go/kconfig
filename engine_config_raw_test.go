package kconfig

import (
	"testing"

	"github.com/kumo-go/kconfig/engine"
)

func TestEngineConfigGetRawNestedValuesIndependent(t *testing.T) {
	v := engine.New()
	v.Set("options", map[string]any{
		"name": "original",
		"nested": map[string]any{
			"value": "original",
		},
		"items": []any{
			"original",
			map[string]any{"value": "original"},
		},
	})

	cfg := newEngineConfig(v, "test")

	raw, st := cfg.GetRaw("options")
	if !st.Ok() {
		t.Fatalf("GetRaw failed: %v", st)
	}

	options, ok := raw.(map[string]any)
	if !ok {
		t.Fatalf("expected map[string]any, got %T", raw)
	}

	options["name"] = "changed"
	options["nested"].(map[string]any)["value"] = "changed"
	options["items"].([]any)[0] = "changed"
	options["items"].([]any)[1].(map[string]any)["value"] = "changed"

	second, st := cfg.GetRaw("options")
	if !st.Ok() {
		t.Fatalf("second GetRaw failed: %v", st)
	}

	current := second.(map[string]any)
	if got := current["name"]; got != "original" {
		t.Fatalf("stored name was modified through GetRaw: %v", got)
	}
	if got := current["nested"].(map[string]any)["value"]; got != "original" {
		t.Fatalf("stored nested value was modified through GetRaw: %v", got)
	}
	if got := current["items"].([]any)[0]; got != "original" {
		t.Fatalf("stored slice value was modified through GetRaw: %v", got)
	}
	if got := current["items"].([]any)[1].(map[string]any)["value"]; got != "original" {
		t.Fatalf("stored nested slice value was modified through GetRaw: %v", got)
	}
}

func TestEngineConfigViewGetRawNestedValuesIndependent(t *testing.T) {
	v := engine.New()
	v.Set("options", map[string]any{
		"nested": map[string]any{"value": "original"},
		"items":  []any{"original"},
	})

	cfg := newEngineConfig(v, "test")

	raw, st := cfg.View().GetRaw("options")
	if !st.Ok() {
		t.Fatalf("View.GetRaw failed: %v", st)
	}

	options := raw.(map[string]any)
	options["nested"].(map[string]any)["value"] = "changed"
	options["items"].([]any)[0] = "changed"

	second, st := cfg.GetRaw("options")
	if !st.Ok() {
		t.Fatalf("GetRaw failed: %v", st)
	}

	current := second.(map[string]any)
	if got := current["nested"].(map[string]any)["value"]; got != "original" {
		t.Fatalf("stored nested value was modified through View.GetRaw: %v", got)
	}
	if got := current["items"].([]any)[0]; got != "original" {
		t.Fatalf("stored slice value was modified through View.GetRaw: %v", got)
	}
}
