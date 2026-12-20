package engine

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEngineCloneNil(t *testing.T) {
	var v *Engine

	require.Nil(t, v.Clone())
}

func TestEngineCloneState(t *testing.T) {
	v := New()

	v.keyDelim = ":"
	v.envPrefix = "APP"
	v.automaticEnvApplied = true
	v.allowEmptyEnv = true
	v.typeByDefValue = true
	v.parents = []string{"parent"}

	v.config = map[string]any{
		"name": "original",
		"nested": map[string]any{
			"value": "original",
			"items": []any{
				"first",
				map[string]any{
					"value": "nested",
				},
			},
		},
		"nil": nil,
	}

	v.override = map[string]any{
		"key": "override",
	}
	v.defaults = map[string]any{
		"key": "default",
	}
	v.kvstore = map[string]any{
		"key": "kvstore",
	}
	v.env = map[string][]string{
		"name": {"APP_NAME", "OLD_APP_NAME"},
	}
	v.aliases = map[string]string{
		"old_name": "name",
	}

	flagValue := stringValue("original")
	flag := &flagValue
	v.pflags = map[string]FlagValue{
		"name": flag,
	}

	cloned := v.Clone()

	require.NotNil(t, cloned)
	require.NotSame(t, v, cloned)

	require.Equal(t, v.keyDelim, cloned.keyDelim)
	require.Equal(t, v.envPrefix, cloned.envPrefix)
	require.Equal(t, v.automaticEnvApplied, cloned.automaticEnvApplied)
	require.Equal(t, v.allowEmptyEnv, cloned.allowEmptyEnv)
	require.Equal(t, v.typeByDefValue, cloned.typeByDefValue)

	require.Equal(t, v.parents, cloned.parents)
	require.Equal(t, v.config, cloned.config)
	require.Equal(t, v.override, cloned.override)
	require.Equal(t, v.defaults, cloned.defaults)
	require.Equal(t, v.kvstore, cloned.kvstore)
	require.Equal(t, v.env, cloned.env)
	require.Equal(t, v.aliases, cloned.aliases)
	require.Equal(t, v.pflags, cloned.pflags)

	require.Nil(t, cloned.config["nil"])
}

func TestEngineCloneIsolation(t *testing.T) {
	v := New()

	v.config = map[string]any{
		"name": "original",
		"nested": map[string]any{
			"value": "original",
			"items": []any{
				"first",
				map[string]any{
					"value": "nested",
				},
			},
		},
	}

	v.parents = []string{"parent"}
	v.env = map[string][]string{
		"name": {"APP_NAME", "OLD_APP_NAME"},
	}
	v.aliases = map[string]string{
		"old_name": "name",
	}

	cloned := v.Clone()

	cloned.parents[0] = "changed"
	cloned.env["name"][0] = "CHANGED"
	cloned.aliases["old_name"] = "changed"

	cloned.config["name"] = "changed"

	nested := cloned.config["nested"].(map[string]any)
	nested["value"] = "changed"
	nested["items"].([]any)[0] = "changed"

	items := nested["items"].([]any)
	items[1].(map[string]any)["value"] = "changed"

	require.Equal(t, "parent", v.parents[0])
	require.Equal(t, "APP_NAME", v.env["name"][0])
	require.Equal(t, "name", v.aliases["old_name"])

	require.Equal(t, "original", v.config["name"])

	originalNested := v.config["nested"].(map[string]any)
	require.Equal(t, "original", originalNested["value"])
	require.Equal(t, "first", originalNested["items"].([]any)[0])
	require.Equal(
		t,
		"nested",
		originalNested["items"].([]any)[1].(map[string]any)["value"],
	)
}

func TestEngineCloneMapIsolation(t *testing.T) {
	v := New()

	v.override = map[string]any{
		"key": "original",
	}
	v.defaults = map[string]any{
		"key": "original",
	}
	v.kvstore = map[string]any{
		"key": "original",
	}

	cloned := v.Clone()

	cloned.override["key"] = "changed"
	cloned.defaults["key"] = "changed"
	cloned.kvstore["key"] = "changed"

	require.Equal(t, "original", v.override["key"])
	require.Equal(t, "original", v.defaults["key"])
	require.Equal(t, "original", v.kvstore["key"])
}

func TestEngineClonePFlags(t *testing.T) {
	v := New()

	flagValue := stringValue("original")
	flag := &flagValue
	v.pflags["name"] = flag

	cloned := v.Clone()

	require.NotNil(t, cloned)

	// FlagValue instances are shared.
	require.Equal(t, flag, cloned.pflags["name"])

	// The pflags maps are independent.
	cloned.pflags["other"] = flag
	require.NotContains(t, v.pflags, "other")

	delete(cloned.pflags, "name")
	require.Contains(t, v.pflags, "name")
}

func TestCloneMapNilValues(t *testing.T) {
	src := map[string]any{
		"nil":   nil,
		"value": "test",
	}

	require.NotPanics(t, func() {
		cloned := cloneMap(src)
		require.Nil(t, cloned["nil"])
		require.Equal(t, "test", cloned["value"])
	})
}

func TestCloneValueNilCollections(t *testing.T) {
	src := map[string]any{
		"map":   map[string]any(nil),
		"slice": []string(nil),
	}

	cloned := cloneMap(src)

	require.Nil(t, cloned["map"])
	require.Nil(t, cloned["slice"])
}

func TestCloneValueNestedCollections(t *testing.T) {
	type nested struct {
		Value string
	}

	src := map[string]any{
		"map": map[string][]nested{
			"items": {
				{Value: "original"},
			},
		},
	}

	cloned := cloneMap(src)

	clonedMap := cloned["map"].(map[string][]nested)
	clonedMap["items"][0].Value = "changed"

	originalMap := src["map"].(map[string][]nested)

	require.Equal(t, "original", originalMap["items"][0].Value)
}

func TestCloneValueArray(t *testing.T) {
	type item struct {
		Value string
	}

	src := [2]item{
		{Value: "first"},
		{Value: "second"},
	}

	cloned := cloneValue(reflect.ValueOf(src)).Interface().([2]item)

	cloned[0].Value = "changed"

	require.Equal(t, "first", src[0].Value)
	require.Equal(t, "second", src[1].Value)
}
