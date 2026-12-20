package engine

import (
	"bytes"
	"testing"

	"github.com/kumo-go/kconfig/identity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestYML(t *testing.T) {
	v := New()
	v.SetConfigType(identity.YamlType)

	st := v.ReadConfig(bytes.NewBuffer(yamlExample))
	require.True(t, st.Ok(), st.Error(), "Error reading YAML data")

	assert.Equal(t, "steve", v.Get("name"))
}

func TestJSON(t *testing.T) {
	v := New()

	v.SetConfigType(identity.JsonType)

	st := v.ReadConfig(bytes.NewBuffer(jsonExample))
	require.True(t, st.Ok(), st.Error(), "Error reading JSON data")

	assert.Equal(t, "0001", v.Get("id"))
}

func TestTOML(t *testing.T) {
	v := New()
	v.SetConfigType(identity.TomlType)

	st := v.ReadConfig(bytes.NewBuffer(tomlExample))
	require.True(t, st.Ok(), st.Error(), "Error reading toml data")

	assert.Equal(t, "TOML Example", v.Get("title"))
}

func TestDotEnv(t *testing.T) {
	v := New()
	v.SetConfigType(identity.EnvType)

	st := v.ReadConfig(bytes.NewBuffer(dotenvExample))
	require.True(t, st.Ok(), st.Error(), "Error reading env data")

	assert.Equal(t, "DotEnv Example", v.Get("title_dotenv"))
}

func TestSizeInBytes(t *testing.T) {
	input := map[string]uint{
		"":               0,
		"b":              0,
		"12 bytes":       0,
		"200000000000gb": 0,
		"12 b":           12,
		"43 MB":          43 * (1 << 20),
		"10mb":           10 * (1 << 20),
		"1gb":            1 << 30,
	}

	for str, expected := range input {
		assert.Equal(t, expected, parseSizeInBytes(str), str)
	}
}
