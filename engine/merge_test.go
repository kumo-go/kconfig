package engine

import (
	"bytes"
	"testing"

	"github.com/kumo-go/kconfig/identity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRemotePrecedence(t *testing.T) {
	v := New()
	v.SetConfigType(identity.JsonType)

	st := v.ReadConfig(bytes.NewBuffer(jsonExample))
	require.True(t, st.Ok(), st.Error(), "Error reading json data")

	assert.Equal(t, "0001", v.Get("id"))

	remote := bytes.NewReader(remoteExample)
	st = v.unmarshalReader(remote, v.kvstore, v.configType)
	require.True(t, st.Ok(), st.Error(), "Error reading json data in to kvstore")

	assert.Equal(t, "0001", v.Get("id"))
	assert.NotEqual(t, "cronut", v.Get("type"))
	assert.Equal(t, "remote", v.Get("newkey"))
	v.Set("newkey", "newvalue")
	assert.NotEqual(t, "remote", v.Get("newkey"))
	assert.Equal(t, "newvalue", v.Get("newkey"))
}

func TestMergeConfig(t *testing.T) {
	v := New()
	v.SetConfigType(identity.YmlType)
	st := v.ReadConfig(bytes.NewBuffer(yamlMergeExampleTgt))
	require.True(t, st.Ok(), st.Error())

	assert.Equal(t, 37890, mustGetInt(t, v, "hello.pop"))
	assert.Equal(t, int32(37890), v.GetInt32("hello.pop"))
	assert.Equal(t, int64(765432101234567), v.GetInt64("hello.largenum"))
	assert.Equal(t, uint8(2), v.GetUint8("hello.pop"))
	assert.Equal(t, uint(37890), v.GetUint("hello.pop"))
	assert.Equal(t, uint16(37890), v.GetUint16("hello.pop"))
	assert.Equal(t, uint32(37890), v.GetUint32("hello.pop"))
	assert.Equal(t, uint64(9223372036854775808), v.GetUint64("hello.num2pow63"))
	assert.Len(t, v.GetStringSlice("hello.world"), 4)
	_, st = v.GetString("fu")
	assert.False(t, st.Ok())

	st = v.MergeConfig(bytes.NewBuffer(yamlMergeExampleSrc))
	require.True(t, st.Ok(), st.Error())

	assert.Equal(t, 45000, mustGetInt(t, v, "hello.pop"))
	assert.Equal(t, int32(45000), v.GetInt32("hello.pop"))
	assert.Equal(t, int64(7654321001234567), v.GetInt64("hello.largenum"))
	assert.Len(t, v.GetStringSlice("hello.world"), 4)
	assert.Len(t, v.GetStringSlice("hello.universe"), 2)
	assert.Len(t, v.GetIntSlice("hello.ints"), 2)
	assert.Equal(t, "bar", mustGetString(t, v, "fu"))
}

func TestMergeConfigWithSetConfigType(t *testing.T) {
	v := New()
	v.SetConfigType(identity.YamlType)

	st := v.MergeConfig(bytes.NewBuffer(yamlMergeExampleSrc))
	require.True(t, st.Ok(), st.Error())
	assert.Equal(t, 45000, mustGetInt(t, v, "hello.pop"))
}

func TestMergeConfigOverrideType(t *testing.T) {
	v := New()
	v.SetConfigType(identity.JsonType)
	st := v.ReadConfig(bytes.NewBuffer(jsonMergeExampleTgt))
	require.True(t, st.Ok(), st.Error())

	st = v.MergeConfig(bytes.NewBuffer(jsonMergeExampleSrc))
	require.True(t, st.Ok(), st.Error())

	assert.Equal(t, "pop str", mustGetString(t, v, "hello.pop"))
	assert.Equal(t, "foo str", mustGetString(t, v, "hello.foo"))
}

func TestMergeConfigNoMerge(t *testing.T) {
	v := New()
	v.SetConfigType(identity.YmlType)
	st := v.ReadConfig(bytes.NewBuffer(yamlMergeExampleTgt))
	require.True(t, st.Ok(), st.Error())

	assert.Equal(t, 37890, mustGetInt(t, v, "hello.pop"))
	assert.Len(t, v.GetStringSlice("hello.world"), 4)
	_, st = v.GetString("fu")
	assert.False(t, st.Ok())

	st = v.ReadConfig(bytes.NewBuffer(yamlMergeExampleSrc))
	require.True(t, st.Ok(), st.Error())

	assert.Equal(t, 45000, mustGetInt(t, v, "hello.pop"))
	assert.Empty(t, v.GetStringSlice("hello.world"))
	assert.Len(t, v.GetStringSlice("hello.universe"), 2)
	assert.Len(t, v.GetIntSlice("hello.ints"), 2)
	assert.Equal(t, "bar", mustGetString(t, v, "fu"))
}

func TestMergeConfigMap(t *testing.T) {
	v := New()
	v.SetConfigType(identity.YmlType)
	st := v.ReadConfig(bytes.NewBuffer(yamlMergeExampleTgt))
	require.True(t, st.Ok(), st.Error())

	assertFn := func(i int) {
		large := v.GetInt64("hello.largenum")
		pop := mustGetInt(t, v, "hello.pop")
		assert.Equal(t, int64(765432101234567), large)
		assert.Equal(t, i, pop)
	}

	assertFn(37890)

	update := map[string]any{
		"Hello": map[string]any{
			"Pop": 1234,
		},
		"World": map[any]any{
			"Rock": 345,
		},
	}

	st = v.MergeConfigMap(update)
	require.True(t, st.Ok(), st.Error())

	assert.Equal(t, 345, mustGetInt(t, v, "world.rock"))

	assertFn(1234)
}
