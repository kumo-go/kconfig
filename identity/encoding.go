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

package identity

import (
	"bufio"
	"bytes"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/kumo-go/kconfig/encoding/dotenv"
	"github.com/kumo-go/kconfig/encoding/json"
	"github.com/kumo-go/kconfig/encoding/toml"
	"github.com/kumo-go/kconfig/encoding/yaml"
	"github.com/kumo-go/status"
)

// Encoder encodes Engine's internal data structures into a byte representation.
type Encoder interface {
	Encode(v map[string]any) ([]byte, status.Status)
}

// Decoder decodes a byte slice into Engine's internal data structures.
type Decoder interface {
	Decode(b []byte, v map[string]any) status.Status
}

// Codec combines Encoder and Decoder interfaces.
type Codec interface {
	Encoder
	Decoder
}

// EncoderRegistry returns an Encoder for a given ConfigType.
type EncoderRegistry interface {
	Encoder(format ConfigType) (Encoder, status.Status)
	EncoderTypes() []ConfigType
}

// DecoderRegistry returns a Decoder for a given ConfigType.
type DecoderRegistry interface {
	Decoder(format ConfigType) (Decoder, status.Status)
	DecoderTypes() []ConfigType
}

// CodecRegistry combines EncoderRegistry and DecoderRegistry interfaces.
type CodecRegistry interface {
	EncoderRegistry
	DecoderRegistry
}

// DefaultCodecRegistry is the default implementation of CodecRegistry.
type DefaultCodecRegistry struct {
	codecs map[ConfigRealType]Codec

	mu   sync.RWMutex
	once sync.Once
}

// NewCodecRegistry creates a new CodecRegistry.
func NewCodecRegistry() *DefaultCodecRegistry {
	r := &DefaultCodecRegistry{}
	r.init()
	return r
}

func (r *DefaultCodecRegistry) init() {
	r.once.Do(func() {
		r.codecs = make(map[ConfigRealType]Codec)
	})
}

// RegisterCodec registers a custom Codec using a configuration extension.
//
// If the extension is not registered, a new ConfigType and ConfigRealType
// are allocated and registered automatically.
func (r *DefaultCodecRegistry) RegisterCodec(
	format string,
	codec Codec,
) status.Status {
	if codec == nil {
		return status.InvalidArgumentErrorf("codec is nil")
	}

	ext := normalizeConfigExt(format)
	if ext == "" {
		return status.InvalidArgumentErrorf("configuration format is empty")
	}

	configType, ok := ConfigTypeFromExt(ext)
	if ok {
		realType, exists := ConfigRealTypeFromExt(ext)
		if !exists {
			return status.InvalidArgumentErrorf(
				"configuration format %q has no real type",
				ext,
			)
		}

		if err := RegisterConfigExt(ext, configType, realType); err != nil {
			return status.InvalidArgumentWrap(
				fmt.Sprintf("register configuration extension %q", ext),
				err,
			)
		}
	} else {
		var err error

		configType, _, err = registerCustomConfigExt(ext)
		if err != nil {
			return status.InvalidArgumentWrap(
				fmt.Sprintf("register configuration extension %q", ext),
				err,
			)
		}
	}

	return r.RegisterCodecByType(configType, codec)
}

// RegisterCodecByType registers a custom Codec for a ConfigType.
func (r *DefaultCodecRegistry) RegisterCodecByType(
	format ConfigType,
	codec Codec,
) status.Status {
	if codec == nil {
		return status.InvalidArgumentErrorf("codec is nil")
	}

	realType, ok := configRealTypeFromConfigType(format)
	if !ok {
		return status.InvalidArgumentErrorf(
			"unsupported configuration type %d",
			format,
		)
	}

	r.init()

	r.mu.Lock()
	defer r.mu.Unlock()

	r.codecs[realType] = codec
	return status.OkStatus()
}

// Encoder returns an Encoder for the given ConfigType.
func (r *DefaultCodecRegistry) Encoder(
	format ConfigType,
) (Encoder, status.Status) {
	codec, ok, st := r.codec(format)
	if !st.Ok() {
		return nil, st
	}

	if !ok {
		return nil, status.NotFoundErrorf(
			"encoder not found for configuration type %d",
			format,
		)
	}

	return codec, status.OkStatus()
}

// Decoder returns a Decoder for the given ConfigType.
func (r *DefaultCodecRegistry) Decoder(
	format ConfigType,
) (Decoder, status.Status) {
	codec, ok, st := r.codec(format)
	if !st.Ok() {
		return nil, st
	}

	if !ok {
		return nil, status.NotFoundErrorf(
			"decoder not found for configuration type %d",
			format,
		)
	}

	return codec, status.OkStatus()
}

// configRealTypeFromConfigType resolves the real encoding type of a ConfigType.
func configRealTypeFromConfigType(
	format ConfigType,
) (ConfigRealType, bool) {
	configExtMu.RLock()
	defer configExtMu.RUnlock()

	var (
		realType ConfigRealType
		found    bool
	)

	for _, value := range supportedExts {
		if value.t != format {
			continue
		}

		if !found {
			realType = value.real
			found = true
			continue
		}

		// A ConfigType must have exactly one real encoding type.
		if realType != value.real {
			return UnknownRealType, false
		}
	}

	return realType, found
}

// codec returns the Codec for a ConfigType.
func (r *DefaultCodecRegistry) codec(
	format ConfigType,
) (Codec, bool, status.Status) {
	switch format {
	case AutoDetectType:
		return nil, false, status.InvalidArgumentErrorf(
			"auto-detect configuration type is not supported",
		)

	case UnknownType:
		return nil, false, status.InvalidArgumentErrorf(
			"unknown configuration type",
		)
	}

	realType, ok := configRealTypeFromConfigType(format)
	if !ok {
		return nil, false, status.InvalidArgumentErrorf(
			"invalid configuration type %d",
			format,
		)
	}

	r.init()

	r.mu.RLock()
	customCodec, registered := r.codecs[realType]
	r.mu.RUnlock()

	if registered {
		return customCodec, true, status.OkStatus()
	}

	switch realType {
	case YamlRealType:
		return yaml.Codec{}, true, status.OkStatus()

	case JsonRealType:
		return json.Codec{}, true, status.OkStatus()

	case TomlRealType:
		return toml.Codec{}, true, status.OkStatus()

	case DotenvRealType, EnvRealType:
		return &dotenv.Codec{}, true, status.OkStatus()

	case IniRealType:
		// INI variants are selected by ConfigType because their
		// dotted-key behavior differs.
		switch format {
		case IniType:
			return iniCodec{dotKeys: false}, true, status.OkStatus()

		case IniDotType:
			return iniCodec{dotKeys: true}, true, status.OkStatus()

		default:
			return nil, false, status.InvalidArgumentErrorf(
				"unsupported INI configuration type %d",
				format,
			)
		}

	case PropertiesRealType, HclRealType, XmlRealType:
		return nil, false, status.OkStatus()

	default:
		return nil, false, status.InvalidArgumentErrorf(
			"invalid configuration real type %d",
			realType,
		)
	}
}

// normalizeConfigExt normalizes a configuration extension.
func normalizeConfigExt(ext string) string {
	ext = strings.TrimSpace(ext)
	ext = strings.TrimPrefix(ext, ".")
	return strings.ToLower(ext)
}

var customConfigExtMu sync.Mutex

// registerCustomConfigExt registers a previously unknown extension.
//
// The new ConfigType and ConfigRealType are allocated after the largest
// values currently present in supportedExts.
func registerCustomConfigExt(
	ext string,
) (ConfigType, ConfigRealType, error) {
	customConfigExtMu.Lock()
	defer customConfigExtMu.Unlock()

	ext = normalizeConfigExt(ext)
	if ext == "" {
		return AutoDetectType, UnknownRealType,
			fmt.Errorf("configuration extension is empty")
	}

	if configType, ok := ConfigTypeFromExt(ext); ok {
		realType, exists := ConfigRealTypeFromExt(ext)
		if !exists {
			return AutoDetectType, UnknownRealType,
				fmt.Errorf(
					"configuration extension %q has no real type",
					ext,
				)
		}

		return configType, realType, nil
	}

	configExtMu.RLock()

	var (
		maxConfigType ConfigType
		maxRealType   ConfigRealType
	)

	for _, value := range supportedExts {
		if value.t > maxConfigType {
			maxConfigType = value.t
		}

		if value.real > maxRealType {
			maxRealType = value.real
		}
	}

	configExtMu.RUnlock()

	configType := maxConfigType + 1
	realType := maxRealType + 1

	if configType == AutoDetectType || configType == UnknownType {
		return AutoDetectType, UnknownRealType,
			fmt.Errorf("no available configuration type")
	}

	if realType == UnknownRealType {
		return AutoDetectType, UnknownRealType,
			fmt.Errorf("no available configuration real type")
	}

	if err := RegisterConfigExt(ext, configType, realType); err != nil {
		return AutoDetectType, UnknownRealType, err
	}

	return configType, realType, nil
}

// iniCodec implements the INI encoding format.
//
// When dotKeys is enabled, dotted keys are expanded into nested maps.
type iniCodec struct {
	dotKeys bool
}

func (c iniCodec) Decode(
	data []byte,
	target map[string]any,
) status.Status {
	scanner := bufio.NewScanner(bytes.NewReader(data))
	section := ""

	for lineNumber := 1; scanner.Scan(); lineNumber++ {
		line := strings.TrimSpace(scanner.Text())

		if line == "" ||
			strings.HasPrefix(line, ";") ||
			strings.HasPrefix(line, "#") {
			continue
		}

		if strings.HasPrefix(line, "[") &&
			strings.HasSuffix(line, "]") {
			section = strings.TrimSpace(line[1 : len(line)-1])
			if section == "" {
				return status.InvalidArgumentErrorf(
					"line %d: empty section name",
					lineNumber,
				)
			}

			continue
		}

		index := strings.IndexAny(line, "=:")
		if index < 0 {
			return status.InvalidArgumentErrorf(
				"line %d: invalid INI entry",
				lineNumber,
			)
		}

		key := strings.TrimSpace(line[:index])
		value := strings.TrimSpace(line[index+1:])

		if key == "" {
			return status.InvalidArgumentErrorf(
				"line %d: empty key",
				lineNumber,
			)
		}

		value = decodeINIValue(value)

		fullKey := key
		if section != "" {
			fullKey = section + "." + key
		}

		if c.dotKeys {
			if st := setINIDottedValue(target, fullKey, value); !st.Ok() {
				return status.InvalidArgumentWrap(
					fmt.Sprintf("line %d: %s", lineNumber, st.Message()),
					st,
				)
			}

			continue
		}

		if section != "" {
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

func setINIDottedValue(
	target map[string]any,
	key string,
	value any,
) status.Status {
	parts := strings.Split(key, ".")
	current := target

	for _, part := range parts[:len(parts)-1] {
		part = strings.TrimSpace(part)
		if part == "" {
			return status.InvalidArgumentErrorf(
				"invalid dotted key %q",
				key,
			)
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
		return status.InvalidArgumentErrorf(
			"invalid dotted key %q",
			key,
		)
	}

	current[last] = value
	return status.OkStatus()
}

func (c iniCodec) Encode(
	values map[string]any,
) ([]byte, status.Status) {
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
				fmt.Fprintf(
					&buf,
					"%s = %v\n",
					childKey,
					nested[childKey],
				)
			}

			buf.WriteByte('\n')
			continue
		}

		fmt.Fprintf(&buf, "%s = %v\n", key, value)
	}

	return buf.Bytes(), status.OkStatus()
}

// EncoderTypes returns all configuration types supported by this registry.
func (r *DefaultCodecRegistry) EncoderTypes() []ConfigType {
	return r.supportedCodecTypes()
}

// DecoderTypes returns all configuration types supported by this registry.
func (r *DefaultCodecRegistry) DecoderTypes() []ConfigType {
	return r.supportedCodecTypes()
}

// supportedCodecTypes returns all configuration types that have a codec.
func (r *DefaultCodecRegistry) supportedCodecTypes() []ConfigType {
	configExtMu.RLock()

	types := make([]ConfigType, 0, len(supportedExts))
	seen := make(map[ConfigType]struct{}, len(supportedExts))

	for _, value := range supportedExts {
		if _, exists := seen[value.t]; exists {
			continue
		}

		seen[value.t] = struct{}{}
		types = append(types, value.t)
	}

	configExtMu.RUnlock()

	supported := make([]ConfigType, 0, len(types))

	for _, format := range types {
		_, ok, st := r.codec(format)
		if !st.Ok() || !ok {
			continue
		}

		supported = append(supported, format)
	}

	sort.Slice(supported, func(i, j int) bool {
		return supported[i] < supported[j]
	})

	return supported
}
