// Copyright © 2014 Steve Francia <spf@spf13.com>.
//
// Use of this source code is governed by an MIT-style
// license that can be found in the LICENSE file.
//
// Engine is an application configuration system.
// It believes that applications can be configured a variety of ways
// via flags, ENVIRONMENT variables, configuration files retrieved
// from the file system, or a remote key/value store.
//
// Each item takes precedence over the item below it:
//
// overrides
// flag
// env
// config
// key/value store
// default

package engine

import (
	"log/slog"
	"reflect"

	"github.com/kumo-go/kconfig/identity"
	"github.com/kumo-go/kconfig/internal/features"
)

var v *Engine

func init() {
	v = New()
}

// New returns an initialized Engine instance.
func New() *Engine {
	v := new(Engine)
	v.keyDelim = "."
	v.config = make(map[string]any)
	v.parents = []string{}
	v.override = make(map[string]any)
	v.defaults = make(map[string]any)
	v.kvstore = make(map[string]any)
	v.pflags = make(map[string]FlagValue)
	v.env = make(map[string][]string)
	v.aliases = make(map[string]string)
	v.typeByDefValue = false
	v.logger = slog.New(&discardHandler{})

	codecRegistry := identity.NewCodecRegistry()

	v.encoderRegistry = codecRegistry
	v.decoderRegistry = codecRegistry

	v.experimentalBindStruct = features.BindStruct

	return v
}

// NewWithOptions creates a new Engine instance.
func NewWithOptions(opts ...Option) *Engine {
	v := New()

	for _, opt := range opts {
		opt.apply(v)
	}

	return v
}

// SetOptions sets the options on the global Engine instance.
//
// Be careful when using this function: subsequent calls may override options you set.
// It's always better to use a local Engine instance.
func SetOptions(opts ...Option) {
	for _, opt := range opts {
		opt.apply(v)
	}
}

// Reset is intended for testing, will reset all to default settings.
// In the public interface for the viper package so applications
// can use it in their testing as well.
func Reset() {
	v = New()
	SupportedExts = []string{
		"json", "toml", "yaml", "yml",
		"properties", "props", "prop",
		"hcl", "tfvars", "dotenv", "env",
		"ini", "ini_dot",
	}
}

// SupportedExts are universally supported extensions.
var SupportedExts = []string{
	"json", "toml", "yaml", "yml",
	"properties", "props", "prop",
	"hcl", "tfvars", "dotenv", "env",
	"ini", "ini_dot",
}

// DecoderTypes returns the configuration types supported by the decoder registry.
func (v *Engine) DecoderTypes() []identity.ConfigType {
	return v.decoderRegistry.DecoderTypes()
}

// Clone creates an independent copy of the Engine.
func (v *Engine) Clone() *Engine {
	if v == nil {
		return nil
	}

	cloned := *v

	cloned.parents = append([]string(nil), v.parents...)
	cloned.config = cloneMap(v.config)
	cloned.override = cloneMap(v.override)
	cloned.defaults = cloneMap(v.defaults)
	cloned.kvstore = cloneMap(v.kvstore)
	cloned.pflags = clonePFlags(v.pflags)
	cloned.env = cloneEnv(v.env)
	cloned.aliases = cloneStringMap(v.aliases)

	return &cloned
}

func cloneMap(src map[string]any) map[string]any {
	if src == nil {
		return nil
	}

	dst := make(map[string]any, len(src))
	visited := make(map[cloneVisit]reflect.Value)

	for key, value := range src {
		if value == nil {
			dst[key] = nil
			continue
		}

		dst[key] = cloneValueWithVisit(reflect.ValueOf(value), visited).Interface()
	}

	return dst
}

type cloneVisit struct {
	typ  reflect.Type
	ptr  uintptr
	kind reflect.Kind
}

func cloneValue(src reflect.Value) reflect.Value {
	return cloneValueWithVisit(src, make(map[cloneVisit]reflect.Value))
}

func cloneValueWithVisit(src reflect.Value, visited map[cloneVisit]reflect.Value) reflect.Value {
	if !src.IsValid() {
		return src
	}

	switch src.Kind() {
	case reflect.Interface:
		if src.IsNil() {
			return reflect.Zero(src.Type())
		}

		dst := reflect.New(src.Type()).Elem()
		dst.Set(cloneValueWithVisit(src.Elem(), visited))
		return dst

	case reflect.Pointer:
		if src.IsNil() {
			return reflect.Zero(src.Type())
		}

		key := cloneVisit{
			typ:  src.Type(),
			ptr:  src.Pointer(),
			kind: src.Kind(),
		}
		if dst, ok := visited[key]; ok {
			return dst
		}

		dst := reflect.New(src.Type().Elem())
		visited[key] = dst
		dst.Elem().Set(cloneValueWithVisit(src.Elem(), visited))
		return dst

	case reflect.Map:
		if src.IsNil() {
			return reflect.Zero(src.Type())
		}

		key := cloneVisit{
			typ:  src.Type(),
			ptr:  src.Pointer(),
			kind: src.Kind(),
		}
		if dst, ok := visited[key]; ok {
			return dst
		}

		dst := reflect.MakeMapWithSize(src.Type(), src.Len())
		visited[key] = dst

		iter := src.MapRange()
		for iter.Next() {
			value := cloneValueWithVisit(iter.Value(), visited)
			dst.SetMapIndex(iter.Key(), value)
		}

		return dst

	case reflect.Slice:
		if src.IsNil() {
			return reflect.Zero(src.Type())
		}

		dst := reflect.MakeSlice(src.Type(), src.Len(), src.Len())

		if src.Len() > 0 {
			key := cloneVisit{
				typ:  src.Type(),
				ptr:  src.Pointer(),
				kind: src.Kind(),
			}
			if existing, ok := visited[key]; ok {
				return existing
			}
			visited[key] = dst
		}

		for i := 0; i < src.Len(); i++ {
			dst.Index(i).Set(cloneValueWithVisit(src.Index(i), visited))
		}

		return dst

	case reflect.Array:
		dst := reflect.New(src.Type()).Elem()

		for i := 0; i < src.Len(); i++ {
			dst.Index(i).Set(cloneValueWithVisit(src.Index(i), visited))
		}

		return dst

	case reflect.Struct:
		dst := reflect.New(src.Type()).Elem()
		dst.Set(src)

		for i := 0; i < src.NumField(); i++ {
			field := src.Type().Field(i)

			// Keep unexported fields unchanged.
			if field.PkgPath != "" {
				continue
			}

			dst.Field(i).Set(cloneValueWithVisit(src.Field(i), visited))
		}

		return dst

	default:
		return src
	}
}

func clonePFlags(src map[string]FlagValue) map[string]FlagValue {
	if src == nil {
		return nil
	}

	dst := make(map[string]FlagValue, len(src))
	for key, value := range src {
		dst[key] = value
	}

	return dst
}

func cloneEnv(src map[string][]string) map[string][]string {
	if src == nil {
		return nil
	}

	dst := make(map[string][]string, len(src))
	for key, value := range src {
		dst[key] = append([]string(nil), value...)
	}

	return dst
}

func cloneStringMap(src map[string]string) map[string]string {
	if src == nil {
		return nil
	}

	dst := make(map[string]string, len(src))
	for key, value := range src {
		dst[key] = value
	}

	return dst
}

// CloneEnvSettings copies environment variable settings from src.
func (v *Engine) CloneEnvSettings(src *Engine) {
	if v == nil || src == nil {
		return
	}

	v.env = cloneEnv(src.env)
	v.envPrefix = src.envPrefix
	v.automaticEnvApplied = src.automaticEnvApplied
	v.allowEmptyEnv = src.allowEmptyEnv
	v.envKeyReplacer = src.envKeyReplacer
}
