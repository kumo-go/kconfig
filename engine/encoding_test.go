package engine

import (
	"testing"

	"github.com/kumo-go/status"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type codec struct{}

func (codec) Encode(_ map[string]any) ([]byte, status.Status) {
	return nil, status.OkStatus()
}

func (codec) Decode(_ []byte, _ map[string]any) status.Status {
	return status.OkStatus()
}

func TestDefaultCodecRegistry(t *testing.T) {
	t.Run("OK", func(t *testing.T) {
		registry := NewCodecRegistry()

		c := codec{}

		st := registry.RegisterCodec("myformat", c)
		require.True(t, st.Ok(), "unexpected status: %v", st)

		encoder, st := registry.Encoder("myformat")
		require.True(t, st.Ok(), "unexpected status: %v", st)

		assert.Equal(t, c, encoder)

		decoder, st := registry.Decoder("myformat")
		require.True(t, st.Ok(), "unexpected status: %v", st)

		assert.Equal(t, c, decoder)
	})

	t.Run("CodecNotFound", func(t *testing.T) {
		registry := NewCodecRegistry()

		_, st := registry.Encoder("myformat")
		require.False(t, st.Ok())

		_, st = registry.Decoder("myformat")
		require.False(t, st.Ok())
	})

	t.Run("FormatIsCaseInsensitive", func(t *testing.T) {
		registry := NewCodecRegistry()

		c := codec{}

		st := registry.RegisterCodec("MYFORMAT", c)
		require.True(t, st.Ok(), "unexpected status: %v", st)

		{
			encoder, st := registry.Encoder("myformat")
			require.True(t, st.Ok(), "unexpected status: %v", st)

			assert.Equal(t, c, encoder)
		}

		{
			encoder, st := registry.Encoder("MYFORMAT")
			require.True(t, st.Ok(), "unexpected status: %v", st)

			assert.Equal(t, c, encoder)
		}

		{
			decoder, st := registry.Decoder("myformat")
			require.True(t, st.Ok(), "unexpected status: %v", st)

			assert.Equal(t, c, decoder)
		}

		{
			decoder, st := registry.Decoder("MYFORMAT")
			require.True(t, st.Ok(), "unexpected status: %v", st)

			assert.Equal(t, c, decoder)
		}
	})

	t.Run("OverrideDefault", func(t *testing.T) {
		registry := NewCodecRegistry()

		c := codec{}

		st := registry.RegisterCodec("yaml", c)
		require.True(t, st.Ok(), "unexpected status: %v", st)

		encoder, st := registry.Encoder("yaml")
		require.True(t, st.Ok(), "unexpected status: %v", st)

		assert.Equal(t, c, encoder)

		decoder, st := registry.Decoder("yaml")
		require.True(t, st.Ok(), "unexpected status: %v", st)

		assert.Equal(t, c, decoder)
	})
}

func TestINICodecDecode(t *testing.T) {
	t.Run("Simple", func(t *testing.T) {
		target := make(map[string]any)

		c := iniCodec{}
		st := c.Decode([]byte("foo = bar\n"), target)
		require.True(t, st.Ok(), "unexpected status: %v", st)

		assert.Equal(t, "bar", target["foo"])
	})

	t.Run("Section", func(t *testing.T) {
		target := make(map[string]any)

		c := iniCodec{}
		st := c.Decode([]byte("[section]\nfoo = bar\n"), target)
		require.True(t, st.Ok(), "unexpected status: %v", st)

		section, ok := target["section"].(map[string]any)
		require.True(t, ok, "expected section map, got %T", target["section"])
		assert.Equal(t, "bar", section["foo"])
	})

	t.Run("DottedKeys", func(t *testing.T) {
		target := make(map[string]any)

		c := iniCodec{dotKeys: true}
		st := c.Decode([]byte("[section]\nfoo.bar = baz\n"), target)
		require.True(t, st.Ok(), "unexpected status: %v", st)

		section, ok := target["section"].(map[string]any)
		require.True(t, ok, "expected section map, got %T", target["section"])

		foo, ok := section["foo"].(map[string]any)
		require.True(t, ok, "expected nested map, got %T", section["foo"])
		assert.Equal(t, "baz", foo["bar"])
	})

	t.Run("QuotedValue", func(t *testing.T) {
		target := make(map[string]any)

		c := iniCodec{}
		st := c.Decode([]byte("foo = \"bar\"\nbaz = 'qux'\n"), target)
		require.True(t, st.Ok(), "unexpected status: %v", st)

		assert.Equal(t, "bar", target["foo"])
		assert.Equal(t, "qux", target["baz"])
	})

	t.Run("CommentsAndEmptyLines", func(t *testing.T) {
		target := make(map[string]any)

		c := iniCodec{}
		st := c.Decode([]byte("; comment\n# comment\n\nfoo = bar\n"), target)
		require.True(t, st.Ok(), "unexpected status: %v", st)

		assert.Equal(t, "bar", target["foo"])
	})

	t.Run("EmptySection", func(t *testing.T) {
		target := make(map[string]any)

		c := iniCodec{}
		st := c.Decode([]byte("[]\nfoo = bar\n"), target)
		require.False(t, st.Ok())
		assert.True(t, st.IsInvalidArgumentError())
		assert.Contains(t, st.Error(), "empty section name")
	})

	t.Run("InvalidEntry", func(t *testing.T) {
		target := make(map[string]any)

		c := iniCodec{}
		st := c.Decode([]byte("foo\n"), target)
		require.False(t, st.Ok())
		assert.True(t, st.IsInvalidArgumentError())
		assert.Contains(t, st.Error(), "invalid INI entry")
	})

	t.Run("EmptyKey", func(t *testing.T) {
		target := make(map[string]any)

		c := iniCodec{}
		st := c.Decode([]byte("= value\n"), target)
		require.False(t, st.Ok())
		assert.True(t, st.IsInvalidArgumentError())
		assert.Contains(t, st.Error(), "empty key")
	})

	t.Run("InvalidDottedKeyWithEmptySegment", func(t *testing.T) {
		target := make(map[string]any)

		c := iniCodec{dotKeys: true}
		st := c.Decode([]byte("[section]\nfoo..bar = baz\n"), target)
		require.False(t, st.Ok())
		assert.True(t, st.IsInvalidArgumentError())
		assert.Contains(t, st.Error(), "line ")
	})

	t.Run("LineNumbersReported", func(t *testing.T) {
		target := make(map[string]any)

		c := iniCodec{}
		st := c.Decode([]byte("; comment\n\nfoo = bar\n\nbroken\n"), target)
		require.False(t, st.Ok())
		assert.True(t, st.IsInvalidArgumentError())
		assert.Contains(t, st.Error(), "line 5")
	})
}

func TestSetINIDottedValue(t *testing.T) {
	t.Run("OK", func(t *testing.T) {
		target := make(map[string]any)

		st := setINIDottedValue(target, "foo.bar", "baz")
		require.True(t, st.Ok(), "unexpected status: %v", st)

		foo, ok := target["foo"].(map[string]any)
		require.True(t, ok, "expected nested map, got %T", target["foo"])
		assert.Equal(t, "baz", foo["bar"])
	})

	t.Run("OverwritesNonMap", func(t *testing.T) {
		target := map[string]any{"foo": "scalar"}

		st := setINIDottedValue(target, "foo.bar", "baz")
		require.True(t, st.Ok(), "unexpected status: %v", st)

		foo, ok := target["foo"].(map[string]any)
		require.True(t, ok, "expected nested map, got %T", target["foo"])
		assert.Equal(t, "baz", foo["bar"])
	})

	t.Run("EmptySegment", func(t *testing.T) {
		target := make(map[string]any)

		st := setINIDottedValue(target, "foo..bar", "baz")
		require.False(t, st.Ok())
		assert.True(t, st.IsInvalidArgumentError())
	})

	t.Run("EmptyLastSegment", func(t *testing.T) {
		target := make(map[string]any)

		st := setINIDottedValue(target, "foo.", "baz")
		require.False(t, st.Ok())
		assert.True(t, st.IsInvalidArgumentError())
	})
}

func TestINICodecEncode(t *testing.T) {
	t.Run("Simple", func(t *testing.T) {
		c := iniCodec{}

		data, st := c.Encode(map[string]any{"foo": "bar"})
		require.True(t, st.Ok(), "unexpected status: %v", st)

		assert.Contains(t, string(data), "foo = bar")
	})

	t.Run("Nested", func(t *testing.T) {
		c := iniCodec{}

		data, st := c.Encode(map[string]any{
			"foo": map[string]any{"bar": "baz"},
		})
		require.True(t, st.Ok(), "unexpected status: %v", st)

		assert.Contains(t, string(data), "[foo]")
		assert.Contains(t, string(data), "bar = baz")
	})
}
