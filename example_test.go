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

package kconfig_test

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/kumo-go/kconfig"
	"github.com/kumo-go/kconfig/identity"
)

func ExampleNewEngineConfig() {
	conf := kconfig.NewEngineConfig("app")

	st := conf.LoadString("name: kumo\nport: 8080\n", identity.YamlType)
	if !st.Ok() {
		panic(st)
	}

	name, st := conf.GetString("name")
	if !st.Ok() {
		panic(st)
	}

	port, st := conf.GetInt("port")
	if !st.Ok() {
		panic(st)
	}

	fmt.Printf("%s:%d\n", name, port)

	// Output:
	// kumo:8080
}

func ExampleConfig_LoadLocalFile() {
	dir, err := os.MkdirTemp("", "kconfig-example-*")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)

	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte("app:\n  name: kumo\n"), 0600); err != nil {
		panic(err)
	}

	manager := &kconfig.Config{
		Creator: kconfig.NewEngineConfig,
	}

	conf, st := manager.LoadLocalFile(path)
	if !st.Ok() {
		panic(st)
	}

	name, st := conf.GetString("app.name")
	if !st.Ok() {
		panic(st)
	}

	fmt.Println(name)

	// Output:
	// kumo
}

func ExampleConfig_StartObserve() {
	dir, err := os.MkdirTemp("", "kconfig-observe-example-*")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)

	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte("app:\n  name: kumo\n"), 0600); err != nil {
		panic(err)
	}

	manager := &kconfig.Config{
		Creator: kconfig.NewEngineConfig,
	}

	if _, st := manager.LoadLocalFile(path); !st.Ok() {
		panic(st)
	}

	if st := manager.StartObserve(); !st.Ok() {
		panic(st)
	}
	defer func() {
		if st := manager.StopObserve(); !st.Ok() {
			panic(st)
		}
	}()

	fmt.Println("observing")

	// Output:
	// observing
}
