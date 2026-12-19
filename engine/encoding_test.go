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
