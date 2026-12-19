// Copyright © 2014 Steve Francia <spf@spf13.com>.
//
// Use of this source code is governed by an MIT-style
// license that can be found in the LICENSE file.

package engine

import (
	"reflect"
	"strings"
	"time"

	"github.com/kumo-go/status"
	"github.com/spf13/cast"
)

func GetEnvPrefix() string { return v.GetEnvPrefix() }

func (v *Engine) GetEnvPrefix() string {
	return v.envPrefix
}

// ConfigFileUsed returns the file used to populate the config registry.
func ConfigFileUsed() string { return v.ConfigFileUsed() }

func (v *Engine) ConfigFileUsed() string { return v.configFile }

// GetEngine gets the global Engine instance.
func GetEngine() *Engine {
	return v
}

// Get can retrieve any value given the key to use.
// Get is case-insensitive for a key.
// Get has the behavior of returning the value associated with the first
// place from where it is set. Engine will check in the following order:
// override, flag, env, config file, key/value store, default
//
// Get returns an interface. For a specific value use one of the Get____ methods.
func Get(key string) any { return v.Get(key) }

func (v *Engine) Get(key string) any {
	lcaseKey := strings.ToLower(key)
	val := v.find(lcaseKey, true)
	if val == nil {
		return nil
	}

	if v.typeByDefValue {
		// TODO(bep) this branch isn't covered by a single test.
		valType := val
		path := strings.Split(lcaseKey, v.keyDelim)
		defVal := v.searchMap(v.defaults, path)
		if defVal != nil {
			valType = defVal
		}

		switch valType.(type) {
		case bool:
			return cast.ToBool(val)
		case string:
			return cast.ToString(val)
		case int32, int16, int8, int:
			return cast.ToInt(val)
		case uint:
			return cast.ToUint(val)
		case uint32:
			return cast.ToUint32(val)
		case uint64:
			return cast.ToUint64(val)
		case int64:
			return cast.ToInt64(val)
		case float64, float32:
			return cast.ToFloat64(val)
		case time.Time:
			return cast.ToTime(val)
		case time.Duration:
			return cast.ToDuration(val)
		case []string:
			return cast.ToStringSlice(val)
		case []int:
			return cast.ToIntSlice(val)
		case []time.Duration:
			return cast.ToDurationSlice(val)
		}
	}

	return val
}

// Sub returns new Engine instance representing a sub tree of this instance.
// Sub is case-insensitive for a key.
func Sub(key string) *Engine { return v.Sub(key) }

func (v *Engine) Sub(key string) *Engine {
	subv := New()
	data := v.Get(key)
	if data == nil {
		return nil
	}

	if reflect.TypeOf(data).Kind() == reflect.Map {
		subv.parents = append([]string(nil), v.parents...)
		subv.parents = append(subv.parents, strings.ToLower(key))
		subv.automaticEnvApplied = v.automaticEnvApplied
		subv.envPrefix = v.envPrefix
		subv.envKeyReplacer = v.envKeyReplacer
		subv.keyDelim = v.keyDelim
		subv.config = cast.ToStringMap(data)
		return subv
	}
	return nil
}

// GetString returns the value associated with the key as a string.
func GetString(key string) (string, status.Status) { return v.GetString(key) }

// GetBool returns the value associated with the key as a boolean.
func GetBool(key string) (bool, status.Status) { return v.GetBool(key) }

// GetInt returns the value associated with the key as an integer.
func GetInt(key string) (int, status.Status) { return v.GetInt(key) }

// GetInt32 returns the value associated with the key as an integer.
func GetInt32(key string) int32 { return v.GetInt32(key) }

func (v *Engine) GetInt32(key string) int32 {
	return cast.ToInt32(v.Get(key))
}

// GetInt64 returns the value associated with the key as an integer.
func GetInt64(key string) int64 { return v.GetInt64(key) }

func (v *Engine) GetInt64(key string) int64 {
	return cast.ToInt64(v.Get(key))
}

// GetUint8 returns the value associated with the key as an unsigned integer.
func GetUint8(key string) uint8 { return v.GetUint8(key) }

func (v *Engine) GetUint8(key string) uint8 {
	return cast.ToUint8(v.Get(key))
}

// GetUint returns the value associated with the key as an unsigned integer.
func GetUint(key string) uint { return v.GetUint(key) }

func (v *Engine) GetUint(key string) uint {
	return cast.ToUint(v.Get(key))
}

// GetUint16 returns the value associated with the key as an unsigned integer.
func GetUint16(key string) uint16 { return v.GetUint16(key) }

func (v *Engine) GetUint16(key string) uint16 {
	return cast.ToUint16(v.Get(key))
}

// GetUint32 returns the value associated with the key as an unsigned integer.
func GetUint32(key string) uint32 { return v.GetUint32(key) }

func (v *Engine) GetUint32(key string) uint32 {
	return cast.ToUint32(v.Get(key))
}

// GetUint64 returns the value associated with the key as an unsigned integer.
func GetUint64(key string) uint64 { return v.GetUint64(key) }

func (v *Engine) GetUint64(key string) uint64 {
	return cast.ToUint64(v.Get(key))
}

// GetFloat64 returns the value associated with the key as a float64.
func GetFloat64(key string) (float64, status.Status) { return v.GetFloat64(key) }

// GetTime returns the value associated with the key as time.
func GetTime(key string) time.Time { return v.GetTime(key) }

func (v *Engine) GetTime(key string) time.Time {
	return cast.ToTime(v.Get(key))
}

// GetDuration returns the value associated with the key as a duration.
func GetDuration(key string) time.Duration { return v.GetDuration(key) }

func (v *Engine) GetDuration(key string) time.Duration {
	return cast.ToDuration(v.Get(key))
}

// GetIntSlice returns the value associated with the key as a slice of int values.
func GetIntSlice(key string) []int { return v.GetIntSlice(key) }

func (v *Engine) GetIntSlice(key string) []int {
	return cast.ToIntSlice(v.Get(key))
}

// GetStringSlice returns the value associated with the key as a slice of strings.
func GetStringSlice(key string) []string { return v.GetStringSlice(key) }

func (v *Engine) GetStringSlice(key string) []string {
	return cast.ToStringSlice(v.Get(key))
}

// GetStringMap returns the value associated with the key as a map of interfaces.
func GetStringMap(key string) map[string]any { return v.GetStringMap(key) }

func (v *Engine) GetStringMap(key string) map[string]any {
	return cast.ToStringMap(v.Get(key))
}

// GetStringMapString returns the value associated with the key as a map of strings.
func GetStringMapString(key string) map[string]string { return v.GetStringMapString(key) }

func (v *Engine) GetStringMapString(key string) map[string]string {
	return cast.ToStringMapString(v.Get(key))
}

// GetStringMapStringSlice returns the value associated with the key as a map to a slice of strings.
func GetStringMapStringSlice(key string) map[string][]string { return v.GetStringMapStringSlice(key) }

func (v *Engine) GetStringMapStringSlice(key string) map[string][]string {
	return cast.ToStringMapStringSlice(v.Get(key))
}

// GetSizeInBytes returns the size of the value associated with the given key
// in bytes.
func GetSizeInBytes(key string) uint { return v.GetSizeInBytes(key) }

func (v *Engine) GetSizeInBytes(key string) uint {
	sizeStr := cast.ToString(v.Get(key))
	return parseSizeInBytes(sizeStr)
}

// IsSet checks to see if the key has been set in any of the data locations.
// IsSet is case-insensitive for a key.
func IsSet(key string) bool { return v.IsSet(key) }

func (v *Engine) IsSet(key string) bool {
	lcaseKey := strings.ToLower(key)
	val := v.find(lcaseKey, false)
	return val != nil
}

// InConfig checks to see if the given key (or an alias) is in the config file.
func InConfig(key string) bool { return v.InConfig(key) }

func (v *Engine) InConfig(key string) bool {
	lcaseKey := strings.ToLower(key)

	// if the requested key is an alias, then return the proper key
	lcaseKey = v.realKey(lcaseKey)
	path := strings.Split(lcaseKey, v.keyDelim)

	return v.searchIndexableWithPathPrefixes(v.config, path) != nil
}

// getValueForConversion returns the effective raw value associated with key.
// It deliberately avoids Get so that typeByDefValue cannot silently convert
// the value before the strict conversion is performed.
func (v *Engine) getValueForConversion(key string) (any, status.Status) {
	value := v.find(strings.ToLower(key), true)
	if value == nil {
		return nil, status.NotFoundErrorf("key %q not found", key)
	}

	return value, status.OkStatus()
}

// GetString returns the value associated with key as a string.
func (v *Engine) GetString(key string) (string, status.Status) {
	value, st := v.getValueForConversion(key)
	if !st.Ok() {
		return "", st
	}

	result, err := cast.ToStringE(value)
	if err != nil {
		return "", status.InvalidArgumentErrorf(
			"convert key %q to string: %v", key, err,
		)
	}

	return result, status.OkStatus()
}

// GetBool returns the value associated with key as a bool.
func (v *Engine) GetBool(key string) (bool, status.Status) {
	value, st := v.getValueForConversion(key)
	if !st.Ok() {
		return false, st
	}

	result, err := cast.ToBoolE(value)
	if err != nil {
		return false, status.InvalidArgumentErrorf(
			"convert key %q to bool: %v", key, err,
		)
	}

	return result, status.OkStatus()
}

// GetInt returns the value associated with key as an int.
func (v *Engine) GetInt(key string) (int, status.Status) {
	value, st := v.getValueForConversion(key)
	if !st.Ok() {
		return 0, st
	}

	result, err := cast.ToIntE(value)
	if err != nil {
		return 0, status.InvalidArgumentErrorf(
			"convert key %q to int: %v", key, err,
		)
	}

	return result, status.OkStatus()
}

// GetFloat64 returns the value associated with key as a float64.
func (v *Engine) GetFloat64(key string) (float64, status.Status) {
	value, st := v.getValueForConversion(key)
	if !st.Ok() {
		return 0, st
	}

	result, err := cast.ToFloat64E(value)
	if err != nil {
		return 0, status.InvalidArgumentErrorf(
			"convert key %q to float64: %v", key, err,
		)
	}

	return result, status.OkStatus()
}
