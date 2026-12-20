// Copyright © 2014 Steve Francia <spf@spf13.com>.
//
// Use of this source code is governed by an MIT-style
// license that can be found in the LICENSE file.

package engine

import (
	"bytes"
	"fmt"
	"io"
	"reflect"
	"strings"

	"github.com/go-viper/mapstructure/v2"
	"github.com/kumo-go/kconfig/identity"
	"github.com/kumo-go/status"
)

// UnmarshalKey takes a single key and unmarshals it into a Struct.
func UnmarshalKey(key string, rawVal any, opts ...DecoderConfigOption) status.Status {
	return v.UnmarshalKey(key, rawVal, opts...)
}

func (v *Engine) UnmarshalKey(key string, rawVal any, opts ...DecoderConfigOption) status.Status {
	return decode(v.Get(key), v.defaultDecoderConfig(rawVal, opts...))
}

// Unmarshal unmarshals the config into a Struct. Make sure that the tags
// on the fields of the structure are properly set.
func Unmarshal(rawVal any, opts ...DecoderConfigOption) status.Status {
	return v.Unmarshal(rawVal, opts...)
}

func (v *Engine) Unmarshal(rawVal any, opts ...DecoderConfigOption) status.Status {
	keys := v.AllKeys()

	if v.experimentalBindStruct {
		structKeys, st := v.decodeStructKeys(rawVal, opts...)
		if !st.Ok() {
			return st
		}

		keys = append(keys, structKeys...)
	}

	return decode(v.getSettings(keys), v.defaultDecoderConfig(rawVal, opts...))
}

func (v *Engine) decodeStructKeys(input any, opts ...DecoderConfigOption) ([]string, status.Status) {
	var structKeyMap map[string]any

	st := decode(input, v.defaultDecoderConfig(&structKeyMap, opts...))
	if !st.Ok() {
		return nil, st
	}

	flattenedStructKeyMap := v.flattenAndMergeMap(map[string]bool{}, structKeyMap, "")

	keys := make([]string, 0, len(flattenedStructKeyMap))
	for key := range flattenedStructKeyMap {
		keys = append(keys, key)
	}

	return keys, status.OkStatus()
}

// defaultDecoderConfig returns default mapstructure.DecoderConfig with support
// of time.Duration values & string slices.
func (v *Engine) defaultDecoderConfig(output any, opts ...DecoderConfigOption) *mapstructure.DecoderConfig {
	decodeHook := v.decodeHook
	if decodeHook == nil {
		decodeHook = mapstructure.ComposeDecodeHookFunc(
			mapstructure.StringToTimeDurationHookFunc(),
			stringToWeakSliceHookFunc(","),
		)
	}

	config := &mapstructure.DecoderConfig{
		Metadata:         nil,
		WeaklyTypedInput: true,
		DecodeHook:       decodeHook,
	}

	for _, opt := range opts {
		opt(config)
	}

	// Do not allow overwriting the output.
	config.Result = output

	return config
}

// As of mapstructure v2.0.0 StringToSliceHookFunc checks if the return type
// is a string slice. This function removes that check.
//
// TODO: implement a function that checks if the value can be converted to
// the return type and use it instead.
func stringToWeakSliceHookFunc(sep string) mapstructure.DecodeHookFunc {
	return func(
		from reflect.Type,
		to reflect.Type,
		data any,
	) (any, error) {
		if from.Kind() != reflect.String || to.Kind() != reflect.Slice {
			return data, nil
		}

		raw := data.(string)
		if raw == "" {
			return []string{}, nil
		}

		return strings.Split(raw, sep), nil
	}
}

// decode is a wrapper around mapstructure.Decode that mimics the WeakDecode functionality.
func decode(input any, config *mapstructure.DecoderConfig) status.Status {
	decoder, err := mapstructure.NewDecoder(config)
	if err != nil {
		return status.InvalidArgumentWrap(err.Error(), err)
	}

	if err := decoder.Decode(input); err != nil {
		return status.InvalidArgumentWrap(err.Error(), err)
	}

	return status.OkStatus()
}

// UnmarshalExact unmarshals the config into a Struct, erroring if a field is
// nonexistent in the destination struct.
func UnmarshalExact(rawVal any, opts ...DecoderConfigOption) status.Status {
	return v.UnmarshalExact(rawVal, opts...)
}

func (v *Engine) UnmarshalExact(rawVal any, opts ...DecoderConfigOption) status.Status {
	config := v.defaultDecoderConfig(rawVal, opts...)
	config.ErrorUnused = true

	keys := v.AllKeys()

	if v.experimentalBindStruct {
		structKeys, st := v.decodeStructKeys(rawVal, opts...)
		if !st.Ok() {
			return st
		}

		keys = append(keys, structKeys...)
	}

	return decode(v.getSettings(keys), config)
}

// ReadConfig will read a configuration file, setting existing keys to nil if
// the key does not exist in the file.
func ReadConfig(in io.Reader) status.Status {
	return v.ReadConfig(in)
}

func (v *Engine) ReadConfig(in io.Reader) status.Status {
	return v.readConfig(in, v.getConfigType())
}

// ReadConfigString reads configuration from a string.
func ReadConfigString(config string, configType identity.ConfigType) status.Status {
	return v.ReadConfigString(config, configType)
}

func (v *Engine) ReadConfigString(config string, configType identity.ConfigType) status.Status {
	return v.readConfig(strings.NewReader(config), configType)
}

// readConfig decodes configuration and replaces the current configuration.
func (v *Engine) readConfig(in io.Reader, configType identity.ConfigType) status.Status {
	config := make(map[string]any)

	if st := v.unmarshalReader(in, config, configType); !st.Ok() {
		return st
	}

	v.config = config
	return status.OkStatus()
}

// MergeConfig merges a new configuration with an existing config.
func MergeConfig(in io.Reader) status.Status {
	return v.MergeConfig(in)
}

func (v *Engine) MergeConfig(in io.Reader) status.Status {
	return v.mergeConfig(in, v.getConfigType())
}

// mergeConfig decodes configuration and merges it into the current configuration.
func (v *Engine) mergeConfig(in io.Reader, configType identity.ConfigType) status.Status {
	config := make(map[string]any)

	if st := v.unmarshalReader(in, config, configType); !st.Ok() {
		return st
	}

	return v.MergeConfigMap(config)
}

// MergeConfigMap merges the configuration from the map given with an existing
// config. Note that the map given may be modified.
func MergeConfigMap(cfg map[string]any) status.Status {
	return v.MergeConfigMap(cfg)
}

func (v *Engine) MergeConfigMap(cfg map[string]any) status.Status {
	if v.config == nil {
		v.config = make(map[string]any)
	}

	insensitiviseMap(cfg)
	mergeMaps(cfg, v.config, nil)

	return status.OkStatus()
}

// WriteConfigTo writes current configuration to an io.Writer.
func WriteConfigTo(w io.Writer) status.Status {
	return v.WriteConfigTo(w)
}

func (v *Engine) WriteConfigTo(w io.Writer) status.Status {
	return v.marshalWriter(w, v.getConfigType())
}

// Serialize serializes the current configuration into a string.
func Serialize(configType identity.ConfigType) (string, status.Status) {
	return v.Serialize(configType)
}

func (v *Engine) Serialize(configType identity.ConfigType) (string, status.Status) {
	var buf bytes.Buffer

	if st := v.marshalWriter(&buf, configType); !st.Ok() {
		return "", st
	}

	return buf.String(), status.OkStatus()
}

func (v *Engine) unmarshalReader(
	in io.Reader,
	config map[string]any,
	configType identity.ConfigType,
) status.Status {
	if configType == identity.AutoDetectType || configType == identity.UnknownType {
		err := fmt.Errorf("cannot decode configuration: unable to determine config type")
		return status.InvalidArgumentWrap(err.Error(), err)
	}

	buf := new(bytes.Buffer)
	if _, err := buf.ReadFrom(in); err != nil {
		return status.InternalWrap(
			fmt.Sprintf("failed to read configuration from input: %v", err),
			err,
		)
	}

	decoder, st := v.decoderRegistry.Decoder(configType)
	if !st.Ok() {
		return st
	}

	if st = decoder.Decode(buf.Bytes(), config); !st.Ok() {
		return st
	}

	insensitiviseMap(config)
	return status.OkStatus()
}

// marshalWriter marshals the current configuration into a Writer.
func (v *Engine) marshalWriter(w io.Writer, configType identity.ConfigType) status.Status {
	config := v.AllSettings()

	encoder, st := v.encoderRegistry.Encoder(configType)
	if !st.Ok() {
		return st
	}

	data, st := encoder.Encode(config)
	if !st.Ok() {
		return st
	}

	if _, err := w.Write(data); err != nil {
		return status.InternalWrap(err.Error(), err)
	}

	return status.OkStatus()
}

// getConfigType returns the configured ConfigType. If automatic detection is
// enabled, it determines the type from the configuration file extension.
func (v *Engine) getConfigType() identity.ConfigType {
	return v.configType
}
