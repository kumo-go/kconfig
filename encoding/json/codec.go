package json

import (
	"bytes"
	"encoding/json"

	"github.com/kumo-go/status"
)

// Codec implements the encoding.Encoder and encoding.Decoder interfaces for JSON encoding.
type Codec struct{}

func (Codec) Encode(v map[string]any) ([]byte, status.Status) {
	// TODO: expose prefix and indent in the Codec as setting?
	b, err := json.MarshalIndent(v, " ", "  ")
	if err != nil {
		return nil, status.InternalWrap(err.Error(), err)
	}

	// Preserve the historical indentation: one space at the root level,
	// with two additional spaces for each nested level.
	lines := bytes.Split(b, []byte("\n"))
	for i := 1; i < len(lines); i++ {
		if bytes.HasPrefix(lines[i], []byte("  ")) {
			lines[i] = lines[i][2:]
		} else if bytes.HasPrefix(lines[i], []byte(" ")) {
			lines[i] = lines[i][1:]
		}
	}

	return bytes.Join(lines, []byte("\n")), status.OkStatus()
}

func (Codec) Decode(b []byte, v map[string]any) status.Status {
	if err := json.Unmarshal(b, &v); err != nil {
		return status.InvalidArgumentWrap(err.Error(), err)
	}
	return status.OkStatus()
}
