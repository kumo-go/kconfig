package engine

import (
	"bufio"
	"bytes"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/kumo-go/kconfig/internal/encoding/dotenv"
	"github.com/kumo-go/kconfig/internal/encoding/json"
	"github.com/kumo-go/kconfig/internal/encoding/toml"
	"github.com/kumo-go/kconfig/internal/encoding/yaml"
	"github.com/kumo-go/status"
)

// Encoder encodes Engine's internal data structures into a byte representation.
type Encoder interface {
	Encode(v map[string]any) ([]byte, status.Status)
}

// Decoder decodes the contents of a byte slice into Engine's internal data structures.
type Decoder interface {
	Decode(b []byte, v map[string]any) status.Status
}

// Codec combines Encoder and Decoder interfaces.
type Codec interface {
	Encoder
	Decoder
}

// EncoderRegistry returns an Encoder for a given format.
type EncoderRegistry interface {
	Encoder(format string) (Encoder, status.Status)
}

// DecoderRegistry returns a Decoder for a given format.
type DecoderRegistry interface {
	Decoder(format string) (Decoder, status.Status)
}

// CodecRegistry combines EncoderRegistry and DecoderRegistry interfaces.
type CodecRegistry interface {
	EncoderRegistry
	DecoderRegistry
}

// WithEncoderRegistry sets a custom EncoderRegistry.
func WithEncoderRegistry(r EncoderRegistry) Option {
	return optionFunc(func(v *Engine) {
		if r != nil {
			v.encoderRegistry = r
		}
	})
}

// WithDecoderRegistry sets a custom DecoderRegistry.
func WithDecoderRegistry(r DecoderRegistry) Option {
	return optionFunc(func(v *Engine) {
		if r != nil {
			v.decoderRegistry = r
		}
	})
}

// WithCodecRegistry sets a custom CodecRegistry.
func WithCodecRegistry(r CodecRegistry) Option {
	return optionFunc(func(v *Engine) {
		if r != nil {
			v.encoderRegistry = r
			v.decoderRegistry = r
		}
	})
}

// DefaultCodecRegistry is a simple implementation of CodecRegistry.
type DefaultCodecRegistry struct {
	codecs map[string]Codec

	mu   sync.RWMutex
	once sync.Once
}

// NewCodecRegistry returns a new CodecRegistry.
func NewCodecRegistry() *DefaultCodecRegistry {
	r := &DefaultCodecRegistry{}
	r.init()
	return r
}

func (r *DefaultCodecRegistry) init() {
	r.once.Do(func() {
		r.codecs = make(map[string]Codec)
	})
}

// RegisterCodec registers a custom Codec.
func (r *DefaultCodecRegistry) RegisterCodec(format string, codec Codec) status.Status {
	if strings.TrimSpace(format) == "" {
		return status.InvalidArgumentErrorf("codec format is empty")
	}
	if codec == nil {
		return status.InvalidArgumentErrorf("codec is nil")
	}

	r.init()

	r.mu.Lock()
	defer r.mu.Unlock()

	r.codecs[strings.ToLower(format)] = codec
	return status.OkStatus()
}

// Encoder implements EncoderRegistry.
func (r *DefaultCodecRegistry) Encoder(format string) (Encoder, status.Status) {
	codec, ok := r.codec(format)
	if !ok {
		return nil, status.NotFoundErrorf("encoder not found for format %q", format)
	}
	return codec, status.OkStatus()
}

// Decoder implements DecoderRegistry.
func (r *DefaultCodecRegistry) Decoder(format string) (Decoder, status.Status) {
	codec, ok := r.codec(format)
	if !ok {
		return nil, status.NotFoundErrorf("decoder not found for format %q", format)
	}
	return codec, status.OkStatus()
}

func (r *DefaultCodecRegistry) codec(format string) (Codec, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	format = strings.ToLower(format)

	if codec, ok := r.codecs[format]; ok {
		return codec, true
	}

	switch format {
	case "yaml", "yml":
		return yaml.Codec{}, true
	case "json":
		return json.Codec{}, true
	case "toml":
		return toml.Codec{}, true
	case "dotenv", "env":
		return &dotenv.Codec{}, true
	case "ini":
		return iniCodec{dotKeys: false}, true
	case "ini_dot":
		return iniCodec{dotKeys: true}, true
	default:
		return nil, false
	}
}

// iniCodec implements the INI encoding format.
// When dotKeys is enabled, dotted keys are expanded into nested maps.
type iniCodec struct {
	dotKeys bool
}

func (c iniCodec) Decode(data []byte, target map[string]any) status.Status {
	scanner := bufio.NewScanner(bytes.NewReader(data))
	section := ""

	for lineNumber := 1; scanner.Scan(); lineNumber++ {
		line := strings.TrimSpace(scanner.Text())

		if line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			continue
		}

		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.TrimSpace(line[1 : len(line)-1])
			if section == "" {
				return status.InvalidArgumentErrorf("line %d: empty section name", lineNumber)
			}
			continue
		}

		index := strings.IndexAny(line, "=:")
		if index < 0 {
			return status.InvalidArgumentErrorf("line %d: invalid INI entry", lineNumber)
		}

		key := strings.TrimSpace(line[:index])
		value := strings.TrimSpace(line[index+1:])

		if key == "" {
			return status.InvalidArgumentErrorf("line %d: empty key", lineNumber)
		}

		value = decodeINIValue(value)

		fullKey := key
		if section != "" {
			fullKey = section + "." + key
		}

		if c.dotKeys {
			if st := setINIDottedValue(target, fullKey, value); !st.Ok() {
				return status.InvalidArgumentWrap(fmt.Sprintf("line %d: %s", lineNumber, st.Message()), st)
			}
		} else if section != "" {
			sectionMap, ok := target[section].(map[string]any)
			if !ok {
				sectionMap = make(map[string]any)
				target[section] = sectionMap
			}
			sectionMap[key] = value
		} else {
			target[key] = value
		}
	}

	if err := scanner.Err(); err != nil {
		return status.InternalWrap(err.Error(), err)
	}

	return status.OkStatus()
}

func decodeINIValue(value string) string {
	if len(value) >= 2 {
		if (value[0] == '"' && value[len(value)-1] == '"') ||
			(value[0] == '\'' && value[len(value)-1] == '\'') {
			return value[1 : len(value)-1]
		}
	}

	return value
}

func setINIDottedValue(target map[string]any, key string, value any) status.Status {
	parts := strings.Split(key, ".")
	current := target

	for _, part := range parts[:len(parts)-1] {
		part = strings.TrimSpace(part)
		if part == "" {
			return status.InvalidArgumentErrorf("invalid dotted key %q", key)
		}

		next, ok := current[part].(map[string]any)
		if !ok {
			next = make(map[string]any)
			current[part] = next
		}
		current = next
	}

	last := strings.TrimSpace(parts[len(parts)-1])
	if last == "" {
		return status.InvalidArgumentErrorf("invalid dotted key %q", key)
	}

	current[last] = value
	return status.OkStatus()
}

func (c iniCodec) Encode(values map[string]any) ([]byte, status.Status) {
	var buf bytes.Buffer

	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	for _, key := range keys {
		value := values[key]

		if nested, ok := value.(map[string]any); ok {
			fmt.Fprintf(&buf, "[%s]\n", key)

			childKeys := make([]string, 0, len(nested))
			for childKey := range nested {
				childKeys = append(childKeys, childKey)
			}
			sort.Strings(childKeys)

			for _, childKey := range childKeys {
				fmt.Fprintf(&buf, "%s = %v\n", childKey, nested[childKey])
			}

			buf.WriteByte('\n')
			continue
		}

		fmt.Fprintf(&buf, "%s = %v\n", key, value)
	}

	return buf.Bytes(), status.OkStatus()
}
