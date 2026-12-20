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

package kconfig

import (
	"strings"
	"testing"
)

func TestEngineConfigCloneBindEnv(t *testing.T) {
	t.Setenv("KCONFIG_CLONE_BIND", "bound")

	cfg := NewEngineConfig("test")
	if st := cfg.BindEnv("test.bind", "KCONFIG_CLONE_BIND"); !st.Ok() {
		t.Fatalf("BindEnv failed: %v", st)
	}

	clone := cfg.Clone()

	got, st := clone.GetString("test.bind")
	if !st.Ok() {
		t.Fatalf("GetString failed: %v", st)
	}
	if got != "bound" {
		t.Fatalf("GetString() = %q, want %q", got, "bound")
	}
}

func TestEngineConfigCloneEnvPrefix(t *testing.T) {
	t.Setenv("KCONFIG_CLONE_PREFIX_KEY", "prefixed")

	cfg := NewEngineConfig("test")
	cfg.SetEnvPrefix("KCONFIG_CLONE_PREFIX")
	cfg.AutomaticEnv()

	clone := cfg.Clone()

	got, st := clone.GetString("key")
	if !st.Ok() {
		t.Fatalf("GetString failed: %v", st)
	}
	if got != "prefixed" {
		t.Fatalf("GetString() = %q, want %q", got, "prefixed")
	}
}

func TestEngineConfigCloneAutomaticEnv(t *testing.T) {
	t.Setenv("KCONFIG_CLONE_AUTO_KEY", "automatic")

	cfg := NewEngineConfig("test")
	cfg.AutomaticEnv()

	clone := cfg.Clone()

	got, st := clone.GetString("kconfig_clone_auto_key")
	if !st.Ok() {
		t.Fatalf("GetString failed: %v", st)
	}
	if got != "automatic" {
		t.Fatalf("GetString() = %q, want %q", got, "automatic")
	}
}

func TestEngineConfigCloneEnvKeyReplacer(t *testing.T) {
	t.Setenv("KCONFIG_CLONE_REPLACE_FOO_BAR", "replaced")

	cfg := NewEngineConfig("test")
	cfg.SetEnvPrefix("KCONFIG_CLONE_REPLACE")
	cfg.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	cfg.AutomaticEnv()

	clone := cfg.Clone()

	got, st := clone.GetString("foo.bar")
	if !st.Ok() {
		t.Fatalf("GetString failed: %v", st)
	}
	if got != "replaced" {
		t.Fatalf("GetString() = %q, want %q", got, "replaced")
	}
}

func TestEngineConfigCloneAllowEmptyEnv(t *testing.T) {
	t.Setenv("KCONFIG_CLONE_EMPTY", "")

	cfg := NewEngineConfig("test")
	cfg.AllowEmptyEnv(true)

	if st := cfg.BindEnv("test.empty", "KCONFIG_CLONE_EMPTY"); !st.Ok() {
		t.Fatalf("BindEnv failed: %v", st)
	}

	clone := cfg.Clone()

	if !clone.Exists("test.empty") {
		t.Fatal("Exists() = false, want true for an explicitly empty environment variable")
	}
}
