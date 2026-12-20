package engine

import (
	"bytes"
	"testing"

	"github.com/kumo-go/kconfig/identity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReadConfigWithSetConfigType(t *testing.T) {
	v := New()
	v.SetConfigType(identity.YamlType)

	st := v.ReadConfig(bytes.NewBuffer(yamlMergeExampleSrc))
	require.True(t, st.Ok())
	assert.Equal(t, 45000, mustGetInt(t, v, "hello.pop"))
}

func TestReadConfig(t *testing.T) {
	t.Run("ok", func(t *testing.T) {
		v := New()
		v.SetConfigType(identity.YamlType)
		st := v.ReadConfig(bytes.NewBuffer(yamlExample))
		require.True(t, st.Ok())
		t.Log(v.AllKeys())

		assert.True(t, v.InConfig("name"))
		assert.True(t, v.InConfig("clothing.jacket"))
		assert.False(t, v.InConfig("state"))
		assert.False(t, v.InConfig("clothing.hat"))
		assert.Equal(t, "steve", v.Get("name"))
		assert.Equal(t, []any{"skateboarding", "snowboarding", "go"}, v.Get("hobbies"))
		assert.Equal(t, map[string]any{"jacket": "leather", "trousers": "denim", "pants": map[string]any{"size": "large"}}, v.Get("clothing"))
		assert.Equal(t, 35, v.Get("age"))
	})

	t.Run("missing config type", func(t *testing.T) {
		v := New()
		st := v.ReadConfig(bytes.NewBuffer(yamlExample))
		require.False(t, st.Ok())
	})
}
