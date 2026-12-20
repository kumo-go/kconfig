// Copyright © 2014 Steve Francia <spf@spf13.com>.
//
// Use of this source code is governed by an MIT-style
// license that can be found in the LICENSE file.

// Engine is an application configuration system.
// It believes that applications can be configured a variety of ways
// via flags, ENVIRONMENT variables, configuration files retrieved
// from the file system, or a remote key/value store.

// Each item takes precedence over the item below it:

// overrides
// flag
// env
// config
// key/value store
// default

package engine

import (
	"log/slog"
	"os"

	"github.com/kumo-go/kconfig/identity"
	"github.com/kumo-go/kconfig/internal/features"
	"github.com/spf13/afero"
)

var v *Engine

func init() {
	v = New()
}

// New returns an initialized Engine instance.
func New() *Engine {
	v := new(Engine)
	v.keyDelim = "."
	v.configName = "config"
	v.configPermissions = os.FileMode(0o644)
	v.fs = afero.NewOsFs()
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

	v.experimentalFinder = features.Finder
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
