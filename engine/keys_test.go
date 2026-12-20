package engine

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/kumo-go/kconfig/identity"
	"github.com/spf13/pflag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAllKeys(t *testing.T) {
	v := New()
	initConfigs(v)

	ks := []string{
		"title",
		"newkey",
		"owner.organization",
		"owner.dob",
		"owner.bio",
		"name",
		"beard",
		"ppu",
		"batters.batter",
		"hobbies",
		"clothing.jacket",
		"clothing.trousers",
		"clothing.pants.size",
		"age",
		"hacker",
		"id",
		"type",
		"eyes",
		"title_dotenv",
		"type_dotenv",
		"name_dotenv",
	}
	dob, _ := time.Parse(time.RFC3339, "1979-05-27T07:32:00Z")
	all := map[string]any{
		"owner": map[string]any{
			"organization": "MongoDB",
			"bio":          "MongoDB Chief Developer Advocate & Hacker at Large",
			"dob":          dob,
		},
		"title": "TOML Example",
		"ppu":   0.55,
		"eyes":  "brown",
		"clothing": map[string]any{
			"trousers": "denim",
			"jacket":   "leather",
			"pants":    map[string]any{"size": "large"},
		},
		"id": "0001",
		"batters": map[string]any{
			"batter": []any{
				map[string]any{"type": "Regular"},
				map[string]any{"type": "Chocolate"},
				map[string]any{"type": "Blueberry"},
				map[string]any{"type": "Devil's Food"},
			},
		},
		"hacker": true,
		"beard":  true,
		"hobbies": []any{
			"skateboarding",
			"snowboarding",
			"go",
		},
		"age":          35,
		"type":         "donut",
		"newkey":       "remote",
		"name":         "Cake",
		"title_dotenv": "DotEnv Example",
		"type_dotenv":  "donut",
		"name_dotenv":  "Cake",
	}

	assert.ElementsMatch(t, ks, v.AllKeys())
	assert.Equal(t, all, v.AllSettings())
}

func TestAllKeysWithEnv(t *testing.T) {
	v := New()

	require.True(t, v.BindEnv("id").Ok())
	require.True(t, v.BindEnv("foo.bar").Ok())
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	t.Setenv("ID", "13")
	t.Setenv("FOO_BAR", "baz")

	assert.ElementsMatch(t, []string{"id", "foo.bar"}, v.AllKeys())
}

func TestIsSet(t *testing.T) {
	v := New()
	v.SetConfigType(identity.YamlType)

	st := v.ReadConfig(bytes.NewBuffer(yamlExample))
	require.True(t, st.Ok(), st.Error())

	v.SetDefault("clothing.shoes", "sneakers")

	assert.True(t, v.IsSet("clothing"))
	assert.True(t, v.IsSet("clothing.jacket"))
	assert.False(t, v.IsSet("clothing.jackets"))
	assert.True(t, v.IsSet("clothing.shoes"))

	assert.False(t, v.IsSet("helloworld"))
	v.Set("helloworld", "fubar")
	assert.True(t, v.IsSet("helloworld"))

	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	require.True(t, v.BindEnv("eyes").Ok())
	require.True(t, v.BindEnv("foo").Ok())
	require.True(t, v.BindEnv("clothing.hat").Ok())
	require.True(t, v.BindEnv("clothing.hats").Ok())

	t.Setenv("FOO", "bar")
	t.Setenv("CLOTHING_HAT", "bowler")

	assert.True(t, v.IsSet("eyes"))
	assert.True(t, v.IsSet("foo"))
	assert.True(t, v.IsSet("clothing.hat"))
	assert.False(t, v.IsSet("clothing.hats"))

	flagset := pflag.NewFlagSet("testisset", pflag.ContinueOnError)
	flagset.Bool("foobaz", false, "foobaz")
	flagset.Bool("barbaz", false, "barbaz")
	foobaz, barbaz := flagset.Lookup("foobaz"), flagset.Lookup("barbaz")

	require.True(t, v.BindPFlag("foobaz", foobaz).Ok())
	require.True(t, v.BindPFlag("barbaz", barbaz).Ok())
	require.NoError(t, barbaz.Value.Set("true"))
	barbaz.Changed = true

	assert.False(t, v.IsSet("foobaz"))
	assert.True(t, v.IsSet("barbaz"))
}

func TestSub(t *testing.T) {
	v := New()
	v.SetConfigType(identity.YamlType)

	st := v.ReadConfig(bytes.NewBuffer(yamlExample))
	require.True(t, st.Ok(), st.Error())

	subv := v.Sub("clothing")
	assert.Equal(t, v.Get("clothing.pants.size"), subv.Get("pants.size"))

	subv = v.Sub("clothing.pants")
	assert.Equal(t, v.Get("clothing.pants.size"), subv.Get("size"))

	subv = v.Sub("clothing.pants.size")
	assert.Equal(t, (*Engine)(nil), subv)

	subv = v.Sub("missing.key")
	assert.Equal(t, (*Engine)(nil), subv)

	subv = v.Sub("clothing")
	assert.Equal(t, []string{"clothing"}, subv.parents)

	subv = v.Sub("clothing").Sub("pants")
	assert.Equal(t, []string{"clothing", "pants"}, subv.parents)
}

func TestSubWithKeyDelimiter(t *testing.T) {
	v := NewWithOptions(KeyDelimiter("::"))
	v.SetConfigType(identity.YamlType)
	r := strings.NewReader(string(yamlExampleWithDot))
	st := v.unmarshalReader(r, v.config, v.configType)
	require.True(t, st.Ok(), st.Error())

	subv := v.Sub("emails")
	assert.Equal(t, "01/02/03", subv.Get("steve@hacker.com::created"))
}

func TestKeyDelimiter(t *testing.T) {
	v := NewWithOptions(KeyDelimiter("::"))
	v.SetConfigType(identity.YamlType)
	r := strings.NewReader(string(yamlExampleWithDot))

	st := v.unmarshalReader(r, v.config, v.configType)
	require.True(t, st.Ok(), st.Error())

	values := map[string]any{
		"image": map[string]any{
			"repository": "someImage",
			"tag":        "1.0.0",
		},
		"ingress": map[string]any{
			"annotations": map[string]any{
				"traefik.frontend.rule.type":                 "PathPrefix",
				"traefik.ingress.kubernetes.io/ssl-redirect": "true",
			},
		},
	}

	v.SetDefault("charts::values", values)

	assert.Equal(t, "leather", mustGetString(t, v, "clothing::jacket"))
	assert.Equal(t, "01/02/03", mustGetString(t, v, "emails::steve@hacker.com::created"))

	type config struct {
		Charts struct {
			Values map[string]any
		}
	}

	expected := config{
		Charts: struct {
			Values map[string]any
		}{
			Values: values,
		},
	}

	var actual config

	st = v.Unmarshal(&actual)
	require.True(t, st.Ok(), st.Error())

	assert.Equal(t, expected, actual)
}

func TestSliceIndexAccess(t *testing.T) {
	v := New()
	v.SetConfigType(identity.YamlType)
	r := strings.NewReader(string(yamlDeepNestedSlices))

	st := v.unmarshalReader(r, v.config, v.configType)
	require.True(t, st.Ok(), st.Error())

	assert.Equal(t, "The Expanse", mustGetString(t, v, "tv.0.title"))
	assert.Equal(t, "February 1, 2017", mustGetString(t, v, "tv.0.seasons.1.first_released"))
	assert.Equal(t, "Static", mustGetString(t, v, "tv.0.seasons.1.episodes.2.title"))
	assert.Equal(t, "December 15, 2015", mustGetString(t, v, "tv.0.seasons.0.episodes.1.air_date"))

	assert.Equal(t, "The Expanse", mustGetString(t, v, "tv.0.title_i18n.USA"))
	assert.Equal(t, "エクスパンス -巨獣めざめる-", mustGetString(t, v, "tv.0.title_i18n.Japan"))

	_, st = v.GetString("tv.0.seasons.2.first_released")
	assert.False(t, st.Ok())

	assert.Equal(t, "Static", mustGetString(t, v, "tv.0.episodes.1.2"))
}
