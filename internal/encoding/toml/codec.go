package toml

import (
	"github.com/kumo-go/status"

	"github.com/pelletier/go-toml/v2"
)

// Codec implements the encoding.Encoder and encoding.Decoder interfaces for TOML encoding.
type Codec struct{}

func (Codec) Encode(v map[string]any) ([]byte, status.Status) {
	b, err := toml.Marshal(v)
	if err != nil {
		return nil, status.InternalWrap(err.Error(), err)
	}
	return b, status.OkStatus()
}

func (Codec) Decode(b []byte, v map[string]any) status.Status {
	if err := toml.Unmarshal(b, &v); err != nil {
		return status.InvalidArgumentWrap(err.Error(), err)
	}
	return status.OkStatus()
}
