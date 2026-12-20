package engine

import (
	"bytes"
	"testing"

	"github.com/kumo-go/kconfig/identity"
	"github.com/kumo-go/kconfig/internal/testutil"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWriteConfig(t *testing.T) {
	fs := afero.NewMemMapFs()
	testCases := map[string]struct {
		configName      string
		inConfigType    identity.ConfigType
		outConfigType   identity.ConfigType
		fileName        string
		input           []byte
		expectedContent []byte
	}{
		"json with file extension": {
			configName:      "c",
			inConfigType:    identity.JsonType,
			outConfigType:   identity.JsonType,
			fileName:        "c.json",
			input:           jsonExample,
			expectedContent: jsonWriteExpected,
		},
		"json without file extension": {
			configName:      "c",
			inConfigType:    identity.JsonType,
			outConfigType:   identity.JsonType,
			fileName:        "c",
			input:           jsonExample,
			expectedContent: jsonWriteExpected,
		},
		"json with file extension and mismatch type": {
			configName:      "c",
			inConfigType:    identity.JsonType,
			outConfigType:   identity.HclType,
			fileName:        "c.json",
			input:           jsonExample,
			expectedContent: jsonWriteExpected,
		},
		"yaml with file extension": {
			configName:      "c",
			inConfigType:    identity.YamlType,
			outConfigType:   identity.YamlType,
			fileName:        "c.yaml",
			input:           yamlExample,
			expectedContent: yamlWriteExpected,
		},
		"yaml without file extension": {
			configName:      "c",
			inConfigType:    identity.YamlType,
			outConfigType:   identity.YamlType,
			fileName:        "c",
			input:           yamlExample,
			expectedContent: yamlWriteExpected,
		},
		"yaml with file extension and mismatch type": {
			configName:      "c",
			inConfigType:    identity.YamlType,
			outConfigType:   identity.JsonType,
			fileName:        "c.yaml",
			input:           yamlExample,
			expectedContent: yamlWriteExpected,
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			v := New()
			v.SetFs(fs)
			v.SetConfigName(tc.fileName)
			v.SetConfigType(tc.inConfigType)

			st := v.ReadConfig(bytes.NewBuffer(tc.input))
			require.True(t, st.Ok(), st.Error())

			v.SetConfigType(tc.outConfigType)
			st = v.WriteConfigAs(tc.fileName)
			require.True(t, st.Ok(), st.Error())

			read, err := afero.ReadFile(fs, tc.fileName)
			require.NoError(t, err)
			assert.Equal(t, tc.expectedContent, read)
		})
	}
}

func TestWriteConfigTOML(t *testing.T) {
	fs := afero.NewMemMapFs()

	testCases := map[string]struct {
		configName string
		configType identity.ConfigType
		fileName   string
		input      []byte
	}{
		"with file extension": {
			configName: "c",
			configType: identity.TomlType,
			fileName:   "c.toml",
			input:      tomlExample,
		},
		"without file extension": {
			configName: "c",
			configType: identity.TomlType,
			fileName:   "c",
			input:      tomlExample,
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			v := New()
			v.SetFs(fs)
			v.SetConfigName(tc.configName)
			v.SetConfigType(tc.configType)

			st := v.ReadConfig(bytes.NewBuffer(tc.input))
			require.True(t, st.Ok(), st.Error())

			st = v.WriteConfigAs(tc.fileName)
			require.True(t, st.Ok(), st.Error())

			v2 := New()
			v2.SetFs(fs)
			v2.SetConfigName(tc.configName)
			v2.SetConfigType(tc.configType)
			v2.SetConfigFile(tc.fileName)

			st = v2.ReadInConfig()
			require.True(t, st.Ok(), st.Error())

			assert.Equal(t, mustGetString(t, v, "title"), mustGetString(t, v2, "title"))
			assert.Equal(t, mustGetString(t, v, "owner.bio"), mustGetString(t, v2, "owner.bio"))
			assert.Equal(t, mustGetString(t, v, "owner.dob"), mustGetString(t, v2, "owner.dob"))
			assert.Equal(t, mustGetString(t, v, "owner.organization"), mustGetString(t, v2, "owner.organization"))
		})
	}
}

func TestWriteConfigDotEnv(t *testing.T) {
	fs := afero.NewMemMapFs()
	testCases := map[string]struct {
		configName string
		configType identity.ConfigType
		fileName   string
		input      []byte
	}{
		"with file extension": {
			configName: "c",
			configType: identity.EnvType,
			fileName:   "c.env",
			input:      dotenvExample,
		},
		"without file extension": {
			configName: "c",
			configType: identity.EnvType,
			fileName:   "c",
			input:      dotenvExample,
		},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			v := New()
			v.SetFs(fs)
			v.SetConfigName(tc.configName)
			v.SetConfigType(tc.configType)

			st := v.ReadConfig(bytes.NewBuffer(tc.input))
			require.True(t, st.Ok(), st.Error())

			st = v.WriteConfigAs(tc.fileName)
			require.True(t, st.Ok(), st.Error())

			v2 := New()
			v2.SetFs(fs)
			v2.SetConfigName(tc.configName)
			v2.SetConfigType(tc.configType)
			v2.SetConfigFile(tc.fileName)

			st = v2.ReadInConfig()
			require.True(t, st.Ok(), st.Error())

			assert.Equal(t, mustGetString(t, v, "title_dotenv"), mustGetString(t, v2, "title_dotenv"))
			assert.Equal(t, mustGetString(t, v, "type_dotenv"), mustGetString(t, v2, "type_dotenv"))
			assert.Equal(t, v.IsSet("kind_dotenv"), v2.IsSet("kind_dotenv"))
			if v.IsSet("kind_dotenv") {
				assert.Equal(t,
					mustGetString(t, v, "kind_dotenv"),
					mustGetString(t, v2, "kind_dotenv"),
				)
			}
		})
	}
}

func TestSafeWriteConfig(t *testing.T) {
	v := New()
	fs := afero.NewMemMapFs()
	v.SetFs(fs)
	v.AddConfigPath("/test")
	v.SetConfigName("c")
	v.SetConfigType(identity.YamlType)

	st := v.ReadConfig(bytes.NewBuffer(yamlExample))
	require.True(t, st.Ok(), st.Error())

	st = v.SafeWriteConfig()
	require.True(t, st.Ok(), st.Error())

	read, err := afero.ReadFile(fs, testutil.AbsFilePath(t, "/test/c.yaml"))
	require.NoError(t, err)
	assert.YAMLEq(t, string(yamlWriteExpected), string(read))
}

func TestSafeWriteConfigWithMissingConfigPath(t *testing.T) {
	v := New()
	fs := afero.NewMemMapFs()
	v.SetFs(fs)
	v.SetConfigName("c")
	v.SetConfigType(identity.YamlType)

	st := v.SafeWriteConfig()
	require.False(t, st.Ok())
	assert.Contains(t, st.Error(), "missing configuration for 'configPath'")
}

func TestSafeWriteConfigWithExistingFile(t *testing.T) {
	v := New()
	fs := afero.NewMemMapFs()
	_, err := fs.Create(testutil.AbsFilePath(t, "/test/c.yaml"))
	require.NoError(t, err)

	v.SetFs(fs)
	v.AddConfigPath("/test")
	v.SetConfigName("c")
	v.SetConfigType(identity.YamlType)

	st := v.SafeWriteConfig()
	require.False(t, st.Ok())
}

func TestSafeWriteAsConfig(t *testing.T) {
	v := New()
	fs := afero.NewMemMapFs()
	v.SetFs(fs)
	v.SetConfigType(identity.YamlType)

	st := v.ReadConfig(bytes.NewBuffer(yamlExample))
	require.True(t, st.Ok(), st.Error())

	st = v.SafeWriteConfigAs("/test/c.yaml")
	require.True(t, st.Ok(), st.Error())

	_, err := afero.ReadFile(fs, "/test/c.yaml")
	require.NoError(t, err)
}

func TestSafeWriteConfigAsWithExistingFile(t *testing.T) {
	v := New()
	fs := afero.NewMemMapFs()
	_, err := fs.Create("/test/c.yaml")
	require.NoError(t, err)

	v.SetFs(fs)

	st := v.SafeWriteConfigAs("/test/c.yaml")
	require.False(t, st.Ok())
}

func TestWriteHiddenFile(t *testing.T) {
	v := New()
	fs := afero.NewMemMapFs()
	_, err := fs.Create(testutil.AbsFilePath(t, "/test/.config"))
	require.NoError(t, err)

	v.SetFs(fs)
	v.SetConfigName(".config")
	v.SetConfigType(identity.YamlType)
	v.AddConfigPath("/test")

	st := v.ReadInConfig()
	require.True(t, st.Ok(), st.Error())

	st = v.WriteConfig()
	require.True(t, st.Ok(), st.Error())
}
