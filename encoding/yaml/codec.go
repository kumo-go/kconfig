package yaml

import (
	"github.com/kumo-go/status"
	"go.yaml.in/yaml/v3"
)

// Codec implements the encoding.Encoder and encoding.Decoder interfaces for YAML encoding.
type Codec struct{}

func (Codec) Encode(v map[string]any) ([]byte, status.Status) {
	b, err := yaml.Marshal(v)
	if err != nil {
		return nil, status.InternalWrap(err.Error(), err)
	}
	return b, status.OkStatus()
}

func (Codec) Decode(b []byte, v map[string]any) status.Status {
	if err := yaml.Unmarshal(b, &v); err != nil {
		return status.InvalidArgumentWrap(err.Error(), err)
	}
	return status.OkStatus()
}
