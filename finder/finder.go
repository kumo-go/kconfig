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
//

package finder

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/kumo-go/kconfig/identity"
	"github.com/kumo-go/status"
)

// FindFile searches for a configuration file by name.
//
// If name has an extension, it searches for that exact filename.
// Otherwise, it searches using all registered configuration extensions.
//
// When no search paths are provided, the current working directory is used.
func FindFile(name string, searchPaths ...string) ([]identity.Identity, status.Status) {
	if name == "" {
		return nil, status.InvalidArgumentErrorf("configuration filename cannot be empty")
	}

	if filepath.Base(name) != name {
		return nil, status.InvalidArgumentErrorf(
			"configuration filename must not contain a directory: %q",
			name,
		)
	}

	extensions := []string{""}
	if filepath.Ext(name) == "" {
		extensions = identity.SupportedExts()
	}

	paths, st := normalizeSearchPaths(searchPaths)
	if !st.Ok() {
		return nil, st
	}

	var candidates []string
	for _, searchPath := range paths {
		for _, ext := range extensions {
			filename := name
			if ext != "" {
				filename += "." + ext
			}

			candidates = append(candidates, filepath.Join(searchPath, filename))
		}
	}

	return resolveCandidates(candidates)
}

// FindPath searches for a configuration file at the specified path.
//
// The path is resolved as a local filesystem path. No extension inference
// or filename expansion is performed.
func FindPath(path string) ([]identity.Identity, status.Status) {
	if strings.TrimSpace(path) == "" {
		return nil, status.InvalidArgumentErrorf("configuration path cannot be empty")
	}

	return resolveCandidates([]string{path})
}

// FindGlob searches for configuration files matching a Glob pattern.
//
// Relative patterns are evaluated against each search path.
// Absolute patterns are evaluated directly.
//
// When no search paths are provided, the current working directory is used.
func FindGlob(pattern string, searchPaths ...string) ([]identity.Identity, status.Status) {
	if strings.TrimSpace(pattern) == "" {
		return nil, status.InvalidArgumentErrorf("configuration glob pattern cannot be empty")
	}

	paths, st := normalizeSearchPaths(searchPaths)
	if !st.Ok() {
		return nil, st
	}

	var candidates []string

	if filepath.IsAbs(pattern) {
		matches, err := filepath.Glob(pattern)
		if err != nil {
			return nil, status.InvalidArgumentWrap(
				fmt.Sprintf("invalid configuration glob pattern %q", pattern),
				err,
			)
		}

		candidates = append(candidates, matches...)
	} else {
		for _, searchPath := range paths {
			fullPattern := filepath.Join(searchPath, pattern)

			matches, err := filepath.Glob(fullPattern)
			if err != nil {
				return nil, status.InvalidArgumentWrap(
					fmt.Sprintf("invalid configuration glob pattern %q", pattern),
					err,
				)
			}

			candidates = append(candidates, matches...)
		}
	}

	return resolveCandidates(candidates)
}

// normalizeSearchPaths returns absolute, cleaned search paths.
//
// The current working directory is used when no paths are provided.
func normalizeSearchPaths(searchPaths []string) ([]string, status.Status) {
	if len(searchPaths) == 0 {
		wd, err := os.Getwd()
		if err != nil {
			return nil, status.InternalWrap("get current working directory", err)
		}

		return []string{filepath.Clean(wd)}, status.OkStatus()
	}

	paths := make([]string, 0, len(searchPaths))
	seen := make(map[string]struct{}, len(searchPaths))

	for _, searchPath := range searchPaths {
		if strings.TrimSpace(searchPath) == "" {
			return nil, status.InvalidArgumentErrorf("search path cannot be empty")
		}

		abs, err := filepath.Abs(searchPath)
		if err != nil {
			return nil, status.InternalWrap(
				fmt.Sprintf("resolve search path %q", searchPath),
				err,
			)
		}

		abs = filepath.Clean(abs)
		if _, ok := seen[abs]; ok {
			continue
		}

		seen[abs] = struct{}{}
		paths = append(paths, abs)
	}

	return paths, status.OkStatus()
}

// resolveCandidates converts existing regular files into identities.
//
// Duplicate paths are removed and results are sorted for deterministic output.
func resolveCandidates(candidates []string) ([]identity.Identity, status.Status) {
	unique := make(map[string]struct{}, len(candidates))
	paths := make([]string, 0, len(candidates))

	for _, candidate := range candidates {
		abs, err := filepath.Abs(candidate)
		if err != nil {
			return nil, status.InternalWrap(
				fmt.Sprintf("resolve configuration path %q", candidate),
				err,
			)
		}

		abs = filepath.Clean(abs)
		if _, ok := unique[abs]; ok {
			continue
		}

		info, err := os.Stat(abs)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}

			return nil, status.InternalWrap(
				fmt.Sprintf("inspect configuration file %q", abs),
				err,
			)
		}

		if !info.Mode().IsRegular() {
			continue
		}

		unique[abs] = struct{}{}
		paths = append(paths, abs)
	}

	if len(paths) == 0 {
		return nil, status.NotFoundErrorf("configuration file not found")
	}

	sort.Strings(paths)

	identities := make([]identity.Identity, 0, len(paths))
	for _, path := range paths {
		id, err := identity.NewIdentity(path)
		if err != nil {
			return nil, status.InternalWrap(
				fmt.Sprintf("create configuration identity for %q", path),
				err,
			)
		}

		identities = append(identities, *id)
	}

	if len(identities) > 1 {
		return identities, status.OutOfRangeErrorf(
			"multiple configuration files matched: %d candidates",
			len(identities),
		)
	}

	return identities, status.OkStatus()
}
