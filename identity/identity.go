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
	"fmt"
	"path"
	"sort"
	"strings"
	"sync"
)

type ConfigType int

const (
	AutoDetectType ConfigType = iota

	// Supported config types.
	TomlType
	YamlType
	YmlType
	JsonType
	IniType
	IniDotType
	PropertiesType
	PropsType
	PropType
	HclType
	TfvarsType
	DotenvType
	EnvType

	// UnknownType marks the beginning of unsupported config types.
	UnknownType

	XmlType
)

// ConfigRealType represents the actual configuration encoding format.
type ConfigRealType int

const (
	UnknownRealType ConfigRealType = iota

	TomlRealType
	YamlRealType
	JsonRealType
	IniRealType
	PropertiesRealType
	HclRealType
	DotenvRealType
	EnvRealType
	XmlRealType
)

type configValue struct {
	t    ConfigType
	real ConfigRealType
}

type Identity struct {
	Type ConfigType
	Url  Uri
}

var (
	configExtMu sync.RWMutex

	supportedExts = map[string]configValue{
		"toml":       {TomlType, TomlRealType},
		"yaml":       {YamlType, YamlRealType},
		"yml":        {YmlType, YamlRealType},
		"json":       {JsonType, JsonRealType},
		"ini":        {IniType, IniRealType},
		"ini_dot":    {IniDotType, IniRealType},
		"properties": {PropertiesType, PropertiesRealType},
		"props":      {PropsType, PropertiesRealType},
		"prop":       {PropType, PropertiesRealType},
		"hcl":        {HclType, HclRealType},
		"tfvars":     {TfvarsType, HclRealType},
		"dotenv":     {DotenvType, DotenvRealType},
		"env":        {EnvType, EnvRealType},
		"xml":        {XmlType, XmlRealType},
	}
)

// NewIdentity creates an identity from a URI or filesystem path.
func NewIdentity(raw string) (*Identity, error) {
	uri, err := Parse(raw)
	if err != nil {
		return nil, err
	}

	return &Identity{
		Type: detectConfigType(uri.KeyPath),
		Url:  *uri,
	}, nil
}

// detectConfigType identifies the configuration type by extension.
func detectConfigType(name string) ConfigType {
	ext := strings.TrimPrefix(strings.ToLower(path.Ext(name)), ".")

	configExtMu.RLock()
	v, ok := supportedExts[ext]
	configExtMu.RUnlock()

	if ok {
		return v.t
	}

	return AutoDetectType
}

// SupportedExt reports whether an extension is registered.
func SupportedExt(ext string) bool {
	ext = normalizeExt(ext)

	configExtMu.RLock()
	_, ok := supportedExts[ext]
	configExtMu.RUnlock()

	return ok
}

// SupportedExts returns all registered extensions.
func SupportedExts() []string {
	configExtMu.RLock()
	defer configExtMu.RUnlock()

	exts := make([]string, 0, len(supportedExts))
	for ext := range supportedExts {
		exts = append(exts, ext)
	}

	sort.Strings(exts)
	return exts
}

// ConfigTypeFromExt returns the configuration type registered for an extension.
func ConfigTypeFromExt(ext string) (ConfigType, bool) {
	configExtMu.RLock()
	v, ok := supportedExts[normalizeExt(ext)]
	configExtMu.RUnlock()

	return v.t, ok
}

// ConfigRealTypeFromExt returns the real encoding type registered for an extension.
func ConfigRealTypeFromExt(ext string) (ConfigRealType, bool) {
	configExtMu.RLock()
	v, ok := supportedExts[normalizeExt(ext)]
	configExtMu.RUnlock()

	return v.real, ok
}

// RegisterConfigExt registers an extension and its configuration types.
func RegisterConfigExt(ext string, typ ConfigType, real ConfigRealType) error {
	ext = normalizeExt(ext)
	if ext == "" {
		return fmt.Errorf("configuration extension is empty")
	}

	if strings.ContainsAny(ext, `/\`) {
		return fmt.Errorf("invalid configuration extension %q", ext)
	}

	if typ == AutoDetectType || typ == UnknownType {
		return fmt.Errorf("invalid configuration type %d", typ)
	}

	if real == UnknownRealType {
		return fmt.Errorf("invalid configuration real type %d", real)
	}

	configExtMu.Lock()
	defer configExtMu.Unlock()

	if existing, ok := supportedExts[ext]; ok {
		if existing.t != typ || existing.real != real {
			return fmt.Errorf(
				"configuration extension %q is already registered with type %d and real type %d",
				ext,
				existing.t,
				existing.real,
			)
		}
		return nil
	}

	supportedExts[ext] = configValue{
		t:    typ,
		real: real,
	}

	return nil
}

// normalizeExt normalizes a configuration extension.
func normalizeExt(ext string) string {
	return strings.TrimPrefix(strings.ToLower(strings.TrimSpace(ext)), ".")
}
