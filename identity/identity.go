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
	"path"
	"sort"
	"strings"
)

type ConfigType int

const (
	AutoDetectType ConfigType = iota

	// Supported config types.
	TomlType
	YamlType
	JsonType
	IniType
	PropertiesType
	HclType
	DotenvType

	// UnknownType marks the beginning of unsupported config types.
	UnknownType

	XmlType
)

type Identity struct {
	Type ConfigType
	Url  Uri
}

var supportedExts = map[string]ConfigType{
	"toml":       TomlType,
	"yaml":       YamlType,
	"yml":        YamlType,
	"json":       JsonType,
	"ini":        IniType,
	"ini_dot":    IniType,
	"properties": PropertiesType,
	"props":      PropertiesType,
	"prop":       PropertiesType,
	"hcl":        HclType,
	"tfvars":     HclType,
	"dotenv":     DotenvType,
	"env":        DotenvType,
	"xml":        XmlType,
}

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
	if typ, ok := supportedExts[ext]; ok {
		return typ
	}

	return AutoDetectType
}

// SupportedExt reports whether an extension is registered.
func SupportedExt(ext string) bool {
	ext = strings.TrimPrefix(strings.ToLower(ext), ".")
	_, ok := supportedExts[ext]
	return ok
}

// SupportedExts returns all registered extensions.
func SupportedExts() []string {
	exts := make([]string, 0, len(supportedExts))
	for ext := range supportedExts {
		exts = append(exts, ext)
	}
	sort.Strings(exts)
	return exts
}
