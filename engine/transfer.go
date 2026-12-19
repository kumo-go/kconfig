// Copyright © 2014 Steve Francia <spf@spf13.com>.
//
// Use of this source code is governed by an MIT-style
// license that can be found in the LICENSE file.

package engine

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"github.com/go-viper/mapstructure/v2"
	"github.com/kumo-go/status"
	"github.com/spf13/afero"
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
		// *TODO: make this optional?*
		structKeys, st := v.decodeStructKeys(rawVal, opts...)
		if !st.Ok() {
			return st
		}

		keys = append(keys, structKeys...)
	}

	// *TODO: struct keys should be enough?*
	return decode(v.getSettings(keys), v.defaultDecoderConfig(rawVal, opts...))
}

func (v *Engine) decodeStructKeys(input any, opts ...DecoderConfigOption) ([]string, status.Status) {
	var structKeyMap map[string]any

	st := decode(input, v.defaultDecoderConfig(&structKeyMap, opts...))
	if !st.Ok() {
		return nil, st
	}

	flattenedStructKeyMap := v.flattenAndMergeMap(map[string]bool{}, structKeyMap, "")

	r := make([]string, 0, len(flattenedStructKeyMap))
	for key := range flattenedStructKeyMap {
		r = append(r, key)
	}

	return r, status.OkStatus()
}

// defaultDecoderConfig returns default mapstructure.DecoderConfig with support
// of time.Duration values & string slices.
func (v *Engine) defaultDecoderConfig(output any, opts ...DecoderConfigOption) *mapstructure.DecoderConfig {
	decodeHook := v.decodeHook
	if decodeHook == nil {
		decodeHook = mapstructure.ComposeDecodeHookFunc(
			mapstructure.StringToTimeDurationHookFunc(),
			// mapstructure.StringToSliceHookFunc(","),
			stringToWeakSliceHookFunc(","),
		)
	}

	c := &mapstructure.DecoderConfig{
		Metadata:         nil,
		WeaklyTypedInput: true,
		DecodeHook:       decodeHook,
	}

	for _, opt := range opts {
		opt(c)
	}

	// Do not allow overwriting the output
	c.Result = output

	return c
}

// As of mapstructure v2.0.0 StringToSliceHookFunc checks if the return type is a string slice.
// This function removes that check.
// *TODO: implement a function that checks if the value can be converted to the return type and use it instead.*
func stringToWeakSliceHookFunc(sep string) mapstructure.DecodeHookFunc {
	return func(
		f reflect.Type,
		t reflect.Type,
		data interface{},
	) (interface{}, error) {
		if f.Kind() != reflect.String || t.Kind() != reflect.Slice {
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

// UnmarshalExact unmarshals the config into a Struct, erroring if a field is nonexistent
// in the destination struct.
func UnmarshalExact(rawVal any, opts ...DecoderConfigOption) status.Status {
	return v.UnmarshalExact(rawVal, opts...)
}

func (v *Engine) UnmarshalExact(rawVal any, opts ...DecoderConfigOption) status.Status {
	config := v.defaultDecoderConfig(rawVal, opts...)
	config.ErrorUnused = true

	keys := v.AllKeys()

	if v.experimentalBindStruct {
		// *TODO: make this optional?*
		structKeys, st := v.decodeStructKeys(rawVal, opts...)
		if !st.Ok() {
			return st
		}

		keys = append(keys, structKeys...)
	}

	// *TODO: struct keys should be enough?*
	return decode(v.getSettings(keys), config)
}

// ReadInConfig will discover and load the configuration file from disk
// and key/value stores, searching in one of the defined paths.
func ReadInConfig() status.Status { return v.ReadInConfig() }

func (v *Engine) ReadInConfig() status.Status {
	v.logger.Info("attempting to read in config file")

	filename, st := v.getConfigFile()
	if !st.Ok() {
		return st
	}

	if !slices.Contains(SupportedExts, v.getConfigType()) {
		return UnsupportedConfigError(v.getConfigType())
	}

	v.logger.Debug("reading file", "file", filename)
	file, err := afero.ReadFile(v.fs, filename)
	if err != nil {
		return status.InternalWrap(err.Error(), err)
	}

	config := make(map[string]any)

	st = v.unmarshalReader(bytes.NewReader(file), config)
	if !st.Ok() {
		return st
	}

	v.config = config
	return status.OkStatus()
}

// MergeInConfig merges a new configuration with an existing config.
func MergeInConfig() status.Status { return v.MergeInConfig() }

func (v *Engine) MergeInConfig() status.Status {
	v.logger.Info("attempting to merge in config file")

	filename, st := v.getConfigFile()
	if !st.Ok() {
		return st
	}

	if !slices.Contains(SupportedExts, v.getConfigType()) {
		return UnsupportedConfigError(v.getConfigType())
	}

	file, err := afero.ReadFile(v.fs, filename)
	if err != nil {
		return status.InternalWrap(err.Error(), err)
	}

	return v.MergeConfig(bytes.NewReader(file))
}

// ReadConfig will read a configuration file, setting existing keys to nil if the
// key does not exist in the file.
func ReadConfig(in io.Reader) status.Status { return v.ReadConfig(in) }

func (v *Engine) ReadConfig(in io.Reader) status.Status {
	config := make(map[string]any)

	st := v.unmarshalReader(in, config)
	if !st.Ok() {
		return st
	}

	v.config = config

	return status.OkStatus()
}

// MergeConfig merges a new configuration with an existing config.
func MergeConfig(in io.Reader) status.Status { return v.MergeConfig(in) }

func (v *Engine) MergeConfig(in io.Reader) status.Status {
	config := make(map[string]any)

	if st := v.unmarshalReader(in, config); !st.Ok() {
		return st
	}

	return v.MergeConfigMap(config)
}

// MergeConfigMap merges the configuration from the map given with an existing config.
// Note that the map given may be modified.
func MergeConfigMap(cfg map[string]any) status.Status { return v.MergeConfigMap(cfg) }

func (v *Engine) MergeConfigMap(cfg map[string]any) status.Status {
	if v.config == nil {
		v.config = make(map[string]any)
	}

	insensitiviseMap(cfg)
	mergeMaps(cfg, v.config, nil)

	return status.OkStatus()
}

// WriteConfig writes the current configuration to a file.
func WriteConfig() status.Status { return v.WriteConfig() }

func (v *Engine) WriteConfig() status.Status {
	filename, st := v.getConfigFile()
	if !st.Ok() {
		return st
	}

	return v.writeConfig(filename, true)
}

// SafeWriteConfig writes current configuration to file only if the file does not exist.
func SafeWriteConfig() status.Status { return v.SafeWriteConfig() }

func (v *Engine) SafeWriteConfig() status.Status {
	if len(v.configPaths) < 1 {
		return status.InvalidArgumentWrap(
			"missing configuration for 'configPath'",
			fmt.Errorf("missing configuration for 'configPath'"),
		)
	}

	return v.SafeWriteConfigAs(filepath.Join(v.configPaths[0], v.configName+"."+v.configType))
}

// WriteConfigAs writes current configuration to a given filename.
func WriteConfigAs(filename string) status.Status { return v.WriteConfigAs(filename) }

func (v *Engine) WriteConfigAs(filename string) status.Status {
	return v.writeConfig(filename, true)
}

// WriteConfigTo writes current configuration to an [io.Writer].
func WriteConfigTo(w io.Writer) status.Status { return v.WriteConfigTo(w) }

func (v *Engine) WriteConfigTo(w io.Writer) status.Status {
	format := strings.ToLower(v.getConfigType())

	if !slices.Contains(SupportedExts, format) {
		return UnsupportedConfigError(format)
	}

	return v.marshalWriter(w, format)
}

// SafeWriteConfigAs writes current configuration to a given filename if it does not exist.
func SafeWriteConfigAs(filename string) status.Status { return v.SafeWriteConfigAs(filename) }

func (v *Engine) SafeWriteConfigAs(filename string) status.Status {
	alreadyExists, err := afero.Exists(v.fs, filename)
	if err != nil {
		return status.InternalWrap(err.Error(), err)
	}

	if alreadyExists {
		return ConfigFileAlreadyExistsError(filename)
	}

	return v.writeConfig(filename, false)
}

func (v *Engine) writeConfig(filename string, force bool) status.Status {
	v.logger.Info("attempting to write configuration to file")

	var configType string

	ext := filepath.Ext(filename)
	if ext != "" && ext != filepath.Base(filename) {
		configType = ext[1:]
	} else {
		configType = v.configType
	}

	if configType == "" {
		err := fmt.Errorf("config type could not be determined for %s", filename)
		return status.InvalidArgumentWrap(err.Error(), err)
	}

	if !slices.Contains(SupportedExts, configType) {
		return UnsupportedConfigError(configType)
	}

	if v.config == nil {
		v.config = make(map[string]any)
	}

	flags := os.O_CREATE | os.O_TRUNC | os.O_WRONLY
	if !force {
		flags |= os.O_EXCL
	}

	f, err := v.fs.OpenFile(filename, flags, v.configPermissions)
	if err != nil {
		return status.InternalWrap(err.Error(), err)
	}
	defer f.Close()

	if st := v.marshalWriter(f, configType); !st.Ok() {
		return st
	}

	if err := f.Sync(); err != nil {
		return status.InternalWrap(err.Error(), err)
	}

	return status.OkStatus()
}

func (v *Engine) unmarshalReader(in io.Reader, c map[string]any) status.Status {
	format := strings.ToLower(v.getConfigType())
	if format == "" {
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

	// *TODO: remove this once SupportedExts is deprecated/removed*
	if !slices.Contains(SupportedExts, format) {
		return UnsupportedConfigError(format)
	}

	decoder, st := v.decoderRegistry.Decoder(format)
	if !st.Ok() {
		return st
	}

	st = decoder.Decode(buf.Bytes(), c)
	if !st.Ok() {
		return st
	}

	insensitiviseMap(c)
	return status.OkStatus()
}

// Marshal a map into Writer.
func (v *Engine) marshalWriter(w io.Writer, configType string) status.Status {
	c := v.AllSettings()

	encoder, st := v.encoderRegistry.Encoder(configType)
	if !st.Ok() {
		return st
	}

	b, st := encoder.Encode(c)
	if !st.Ok() {
		return st
	}

	if _, err := w.Write(b); err != nil {
		return status.InternalWrap(err.Error(), err)
	}

	return status.OkStatus()
}

func (v *Engine) getConfigType() string {
	if v.configType != "" {
		return v.configType
	}

	cf, st := v.getConfigFile()
	if !st.Ok() {
		return ""
	}

	ext := filepath.Ext(cf)

	if len(ext) > 1 {
		return ext[1:]
	}

	return ""
}

func (v *Engine) getConfigFile() (string, status.Status) {
	if v.configFile == "" {
		cf, st := v.findConfigFile()
		if !st.Ok() {
			return "", st
		}

		v.configFile = cf
	}

	return v.configFile, status.OkStatus()
}
