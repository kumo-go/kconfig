package engine

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/kumo-go/kconfig/identity"
	"github.com/spf13/cast"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var yamlExampleWithExtras = []byte(`Existing: true
Bogus: true
`)

type testUnmarshalExtra struct {
	Existing bool
}

var tomlExample = []byte(`
title = "TOML Example"

[owner]
organization = "MongoDB"
Bio = "MongoDB Chief Developer Advocate & Hacker at Large"
dob = 1979-05-27T07:32:00Z # First class dates? Why not?`)

var dotenvExample = []byte(`
TITLE_DOTENV="DotEnv Example"
TYPE_DOTENV=donut
NAME_DOTENV=Cake`)

var jsonExample = []byte(`{
"id": "0001",
"type": "donut",
"name": "Cake",
"ppu": 0.55,
"batters": {
		"batter": [
				{ "type": "Regular" },
				{ "type": "Chocolate" },
				{ "type": "Blueberry" },
				{ "type": "Devil's Food" }
			]
	}
}`)

var remoteExample = []byte(`{
"id":"0002",
"type":"cronut",
"newkey":"remote"
}`)

func initConfigs(v *Engine) {
	var r io.Reader
	v.SetConfigType(identity.YamlType)
	r = bytes.NewReader(yamlExample)
	v.unmarshalReader(r, v.config, v.configType)

	v.SetConfigType(identity.JsonType)
	r = bytes.NewReader(jsonExample)
	v.unmarshalReader(r, v.config, v.configType)

	v.SetConfigType(identity.TomlType)
	r = bytes.NewReader(tomlExample)
	v.unmarshalReader(r, v.config, v.configType)

	v.SetConfigType(identity.EnvType)
	r = bytes.NewReader(dotenvExample)
	v.unmarshalReader(r, v.config, v.configType)

	v.SetConfigType(identity.JsonType)
	remote := bytes.NewReader(remoteExample)
	v.unmarshalReader(remote, v.kvstore, v.configType)
}

func initConfig(typ identity.ConfigType, config string, v *Engine) {
	v.SetConfigType(typ)
	r := strings.NewReader(config)

	if st := v.unmarshalReader(r, v.config, v.configType); !st.Ok() {
		panic(st)
	}
}

// initDirs makes directories for testing.
func initDirs(t *testing.T) (string, string) {
	var (
		testDirs = []string{`a a`, `b`, `C_`}
		config   = `improbable`
	)

	if runtime.GOOS != "windows" {
		testDirs = append(testDirs, `d\d`)
	}

	root := t.TempDir()

	for _, dir := range testDirs {
		innerDir := filepath.Join(root, dir)
		err := os.Mkdir(innerDir, 0o750)
		require.NoError(t, err)

		err = os.WriteFile(
			filepath.Join(innerDir, config+".toml"),
			[]byte(`key = "value is `+dir+`"`+"\n"),
			0o640)
		require.NoError(t, err)
	}

	return root, config
}

// stubs for PFlag Values.

type stringValue string

func (s *stringValue) HasChanged() bool {
	return false
}

func (s *stringValue) Name() string {
	return "test"
}

func (s *stringValue) ValueString() string {
	return string(*s)
}

func (s *stringValue) ValueType() string {
	return "string"
}

func newStringValue(val string, p *string) *stringValue {
	*p = val
	return (*stringValue)(p)
}

func (s *stringValue) Set(val string) error {
	*s = stringValue(val)
	return nil
}

func (s *stringValue) Type() string {
	return "string"
}

func (s *stringValue) String() string {
	return string(*s)
}

var yamlInvalid = []byte(`hash: map
- foo
- bar
`)

var jsonWriteExpected = []byte(`{
 "batters": {
   "batter": [
     {
       "type": "Regular"
     },
     {
       "type": "Chocolate"
     },
     {
       "type": "Blueberry"
     },
     {
       "type": "Devil's Food"
     }
   ]
 },
 "id": "0001",
 "name": "Cake",
 "ppu": 0.55,
 "type": "donut"
}`)

var yamlMergeExampleTgt = []byte(`
hello:
   pop: 37890
   largenum: 765432101234567
   num2pow63: 9223372036854775808
   universe: null
   world:
   - us
   - uk
   - fr
   - de
`)

var yamlMergeExampleSrc = []byte(`
hello:
   pop: 45000
   largenum: 7654321001234567
   universe:
   - mw
   - ad
   ints:
   - 1
   - 2
fu: bar
`)

var jsonMergeExampleTgt = []byte(`
{
   "hello": {
      "foo": null,
      "pop": 123456
   }
}
`)

var jsonMergeExampleSrc = []byte(`
{
   "hello": {
      "foo": "foo str",
      "pop": "pop str"
   }
}
`)

func doTestCaseInsensitive(t *testing.T, typ identity.ConfigType, config string) {
	v := New()
	initConfig(typ, config, v)
	v.Set("RfD", true)
	assert.Equal(t, true, v.Get("rfd"))
	assert.Equal(t, true, v.Get("rFD"))
	assert.Equal(t, 1, cast.ToInt(v.Get("abcd")))
	assert.Equal(t, 1, cast.ToInt(v.Get("Abcd")))
	assert.Equal(t, 2, cast.ToInt(v.Get("ef.gh")))
	assert.Equal(t, 3, cast.ToInt(v.Get("ef.ijk")))
	assert.Equal(t, 4, cast.ToInt(v.Get("ef.lm.no")))
	assert.Equal(t, 5, cast.ToInt(v.Get("ef.lm.p.q")))
}

var yamlDeepNestedSlices = []byte(`TV:
- title: "The Expanse"
  title_i18n:
    USA: "The Expanse"
    Japan: "エクスパンス -巨獣めざめる-"
  seasons:
  - first_released: "December 14, 2015"
    episodes:
    - title: "Dulcinea"
      air_date: "December 14, 2015"
    - title: "The Big Empty"
      air_date: "December 15, 2015"
    - title: "Remember the Cant"
      air_date: "December 22, 2015"
  - first_released: "February 1, 2017"
    episodes:
    - title: "Safe"
      air_date: "February 1, 2017"
    - title: "Doors & Corners"
      air_date: "February 1, 2017"
    - title: "Static"
      air_date: "February 8, 2017"
  episodes:
    - ["Dulcinea", "The Big Empty", "Remember the Cant"]
    - ["Safe", "Doors & Corners", "Static"]
`)

// Skip some tests on Windows that kept failing when Windows was added to the CI as a target.
func skipWindows(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Skip test on Windows")
	}
}
