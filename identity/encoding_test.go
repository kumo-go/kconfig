// Copyright (C) 2026 Kumo inc. and its affiliates. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//  http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//

package identity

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

		configType, ok := ConfigTypeFromExt("myformat")
		require.True(t, ok)

		encoder, st := registry.Encoder(configType)
		require.True(t, st.Ok(), "unexpected status: %v", st)
		assert.Equal(t, c, encoder)

		decoder, st := registry.Decoder(configType)
		require.True(t, st.Ok(), "unexpected status: %v", st)
		assert.Equal(t, c, decoder)
	})

	t.Run("CodecNotFound", func(t *testing.T) {
		registry := NewCodecRegistry()

		_, st := registry.Encoder(PropertiesType)
		require.False(t, st.Ok())

		_, st = registry.Decoder(PropertiesType)
		require.False(t, st.Ok())
	})

	t.Run("FormatIsCaseInsensitive", func(t *testing.T) {
		registry := NewCodecRegistry()
		c := codec{}

		st := registry.RegisterCodec("MYFORMAT", c)
		require.True(t, st.Ok(), "unexpected status: %v", st)

		configType, ok := ConfigTypeFromExt("myformat")
		require.True(t, ok)

		encoder, st := registry.Encoder(configType)
		require.True(t, st.Ok(), "unexpected status: %v", st)
		assert.Equal(t, c, encoder)

		decoder, st := registry.Decoder(configType)
		require.True(t, st.Ok(), "unexpected status: %v", st)
		assert.Equal(t, c, decoder)
	})

	t.Run("OverrideDefault", func(t *testing.T) {
		registry := NewCodecRegistry()
		c := codec{}

		configType, ok := ConfigTypeFromExt("yaml")
		require.True(t, ok)

		st := registry.RegisterCodec("yaml", c)
		require.True(t, st.Ok(), "unexpected status: %v", st)

		encoder, st := registry.Encoder(configType)
		require.True(t, st.Ok(), "unexpected status: %v", st)
		assert.Equal(t, c, encoder)

		decoder, st := registry.Decoder(configType)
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

func TestDefaultCodecRegistryCustomFormat(t *testing.T) {
	t.Run("RegisterAutomaticallyRegistersExtension", func(t *testing.T) {
		registry := NewCodecRegistry()
		c := codec{}

		const ext = "custom-auto-register"

		st := registry.RegisterCodec(ext, c)
		require.True(t, st.Ok(), "unexpected status: %v", st)

		assert.True(t, SupportedExt(ext))

		configType, ok := ConfigTypeFromExt(ext)
		require.True(t, ok)

		realType, ok := ConfigRealTypeFromExt(ext)
		require.True(t, ok)

		assert.NotEqual(t, AutoDetectType, configType)
		assert.NotEqual(t, UnknownType, configType)
		assert.NotEqual(t, UnknownRealType, realType)

		encoder, st := registry.Encoder(configType)
		require.True(t, st.Ok(), "unexpected status: %v", st)
		assert.Equal(t, c, encoder)

		decoder, st := registry.Decoder(configType)
		require.True(t, st.Ok(), "unexpected status: %v", st)
		assert.Equal(t, c, decoder)
	})

	t.Run("RegisterSameExtensionAgain", func(t *testing.T) {
		registry := NewCodecRegistry()
		c := codec{}

		const ext = "custom-register-again"

		st := registry.RegisterCodec(ext, c)
		require.True(t, st.Ok(), "unexpected status: %v", st)

		st = registry.RegisterCodec(ext, c)
		require.True(t, st.Ok(), "unexpected status: %v", st)

		configType, ok := ConfigTypeFromExt(ext)
		require.True(t, ok)

		encoder, st := registry.Encoder(configType)
		require.True(t, st.Ok(), "unexpected status: %v", st)
		assert.Equal(t, c, encoder)
	})

	t.Run("CustomExtensionIsCaseInsensitive", func(t *testing.T) {
		registry := NewCodecRegistry()
		c := codec{}

		st := registry.RegisterCodec("CustomCaseFormat", c)
		require.True(t, st.Ok(), "unexpected status: %v", st)

		configType, ok := ConfigTypeFromExt("customcaseformat")
		require.True(t, ok)

		encoder, st := registry.Encoder(configType)
		require.True(t, st.Ok(), "unexpected status: %v", st)
		assert.Equal(t, c, encoder)

		decoder, st := registry.Decoder(configType)
		require.True(t, st.Ok(), "unexpected status: %v", st)
		assert.Equal(t, c, decoder)
	})

	t.Run("CustomExtensionWithLeadingDot", func(t *testing.T) {
		registry := NewCodecRegistry()
		c := codec{}

		st := registry.RegisterCodec(".custom-dot-format", c)
		require.True(t, st.Ok(), "unexpected status: %v", st)

		configType, ok := ConfigTypeFromExt("custom-dot-format")
		require.True(t, ok)

		encoder, st := registry.Encoder(configType)
		require.True(t, st.Ok(), "unexpected status: %v", st)
		assert.Equal(t, c, encoder)
	})

	t.Run("NilCodecDoesNotRegisterExtension", func(t *testing.T) {
		registry := NewCodecRegistry()

		const ext = "custom-nil-codec"

		st := registry.RegisterCodec(ext, nil)
		require.False(t, st.Ok())

		assert.False(t, SupportedExt(ext))
	})

	t.Run("ExistingExtensionKeepsItsType", func(t *testing.T) {
		registry := NewCodecRegistry()
		c := codec{}

		beforeType, ok := ConfigTypeFromExt("yaml")
		require.True(t, ok)

		beforeRealType, ok := ConfigRealTypeFromExt("yaml")
		require.True(t, ok)

		st := registry.RegisterCodec("yaml", c)
		require.True(t, st.Ok(), "unexpected status: %v", st)

		afterType, ok := ConfigTypeFromExt("yaml")
		require.True(t, ok)

		afterRealType, ok := ConfigRealTypeFromExt("yaml")
		require.True(t, ok)

		assert.Equal(t, beforeType, afterType)
		assert.Equal(t, beforeRealType, afterRealType)

		encoder, st := registry.Encoder(afterType)
		require.True(t, st.Ok(), "unexpected status: %v", st)
		assert.Equal(t, c, encoder)
	})
}
