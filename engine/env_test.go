package engine

import (
	"bytes"
	"strings"
	"testing"

	"github.com/kumo-go/kconfig/identity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEnv(t *testing.T) {
	v := New()
	v.SetConfigType(identity.JsonType)

	st := v.ReadConfig(bytes.NewBuffer(jsonExample))
	require.True(t, st.Ok(), st.Error(), "Error reading json data")

	require.True(t, v.BindEnv("id").Ok())
	require.True(t, v.BindEnv("f", "FOOD", "OLD_FOOD").Ok())

	t.Setenv("ID", "13")
	t.Setenv("FOOD", "apple")
	t.Setenv("OLD_FOOD", "banana")
	t.Setenv("NAME", "crunk")

	assert.Equal(t, "13", v.Get("id"))
	assert.Equal(t, "apple", v.Get("f"))
	assert.Equal(t, "Cake", v.Get("name"))

	v.AutomaticEnv()

	assert.Equal(t, "crunk", v.Get("name"))
}

func TestMultipleEnv(t *testing.T) {
	v := New()
	v.SetConfigType(identity.JsonType)

	st := v.ReadConfig(bytes.NewBuffer(jsonExample))
	require.True(t, st.Ok(), st.Error(), "Error reading json data")

	require.True(t, v.BindEnv("f", "FOOD", "OLD_FOOD").Ok())

	t.Setenv("OLD_FOOD", "banana")

	assert.Equal(t, "banana", v.Get("f"))
}

func TestEmptyEnv(t *testing.T) {
	v := New()
	v.SetConfigType(identity.JsonType)

	st := v.ReadConfig(bytes.NewBuffer(jsonExample))
	require.True(t, st.Ok(), st.Error(), "Error reading json data")

	require.True(t, v.BindEnv("type").Ok())
	require.True(t, v.BindEnv("name").Ok())

	t.Setenv("TYPE", "")

	assert.Equal(t, "donut", v.Get("type"))
	assert.Equal(t, "Cake", v.Get("name"))
}

func TestEmptyEnv_Allowed(t *testing.T) {
	v := New()
	v.SetConfigType(identity.JsonType)

	st := v.ReadConfig(bytes.NewBuffer(jsonExample))
	require.True(t, st.Ok(), st.Error(), "Error reading json data")

	v.AllowEmptyEnv(true)

	require.True(t, v.BindEnv("type").Ok())
	require.True(t, v.BindEnv("name").Ok())

	t.Setenv("TYPE", "")

	assert.Equal(t, "", v.Get("type"))
	assert.Equal(t, "Cake", v.Get("name"))
}

func TestEnvPrefix(t *testing.T) {
	v := New()
	v.SetConfigType(identity.JsonType)

	st := v.ReadConfig(bytes.NewBuffer(jsonExample))
	require.True(t, st.Ok(), st.Error(), "Error reading json data")

	v.SetEnvPrefix("foo")
	require.True(t, v.BindEnv("id").Ok())
	require.True(t, v.BindEnv("f", "FOOD").Ok())

	t.Setenv("FOO_ID", "13")
	t.Setenv("FOOD", "apple")
	t.Setenv("FOO_NAME", "crunk")

	assert.Equal(t, "13", v.Get("id"))
	assert.Equal(t, "apple", v.Get("f"))
	assert.Equal(t, "Cake", v.Get("name"))

	v.AutomaticEnv()

	assert.Equal(t, "crunk", v.Get("name"))
}

func TestAutoEnv(t *testing.T) {
	v := New()

	v.AutomaticEnv()

	t.Setenv("FOO_BAR", "13")

	assert.Equal(t, "13", v.Get("foo_bar"))
}

func TestAutoEnvWithPrefix(t *testing.T) {
	v := New()
	v.AutomaticEnv()
	v.SetEnvPrefix("Baz")
	t.Setenv("BAZ_BAR", "13")
	assert.Equal(t, "13", v.Get("bar"))
}

func TestSetEnvKeyReplacer(t *testing.T) {
	v := New()
	v.AutomaticEnv()

	t.Setenv("REFRESH_INTERVAL", "30s")

	replacer := strings.NewReplacer("-", "_")
	v.SetEnvKeyReplacer(replacer)

	assert.Equal(t, "30s", v.Get("refresh-interval"))
}

func TestEnvKeyReplacer(t *testing.T) {
	v := NewWithOptions(EnvKeyReplacer(strings.NewReplacer("-", "_")))
	v.AutomaticEnv()
	t.Setenv("REFRESH_INTERVAL", "30s")
	assert.Equal(t, "30s", v.Get("refresh-interval"))
}

func TestEnvSubConfig(t *testing.T) {
	v := New()
	v.SetConfigType(identity.YamlType)

	st := v.ReadConfig(bytes.NewBuffer(yamlExample))
	require.True(t, st.Ok(), st.Error(), "Error reading json data")

	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	t.Setenv("CLOTHING_PANTS_SIZE", "small")
	subv := v.Sub("clothing").Sub("pants")
	assert.Equal(t, "small", subv.Get("size"))

	v.SetEnvPrefix("foo")
	subWithPrefix := v.Sub("clothing").Sub("pants")
	t.Setenv("FOO_CLOTHING_PANTS_SIZE", "large")
	assert.Equal(t, "large", subWithPrefix.Get("size"))
}
