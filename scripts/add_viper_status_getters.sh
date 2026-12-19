
#!/usr/bin/env bash
set -euo pipefail

ROOT="$(git rev-parse --show-toplevel)"
cd "$ROOT"

TARGET="viper/get_status.go"

if [[ ! -f "viper/viper.go" ]]; then
    echo "ERROR: viper/viper.go not found; run this script at the kconfig repository."
    exit 1
fi

if [[ -e "$TARGET" ]]; then
    echo "ERROR: $TARGET already exists; refusing to overwrite."
    exit 1
fi

if ! grep -q '"github.com/spf13/cast"' viper/viper.go; then
    echo "ERROR: cannot confirm the existing cast dependency in viper/viper.go."
    exit 1
fi

cat > "$TARGET" <<'EOF'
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

package viper

import (
	"fmt"
	"strings"

	"github.com/spf13/cast"
)

// getValueForConversion returns the effective raw value associated with key.
// It deliberately avoids Get so that typeByDefValue cannot silently convert
// the value before the strict conversion is performed.
func (v *Engine) getValueForConversion(key string) (any, error) {
	value := v.find(strings.ToLower(key), true)
	if value == nil {
		return nil, fmt.Errorf("key %q not found", key)
	}

	return value, nil
}

// GetStringE returns the value associated with key as a string.
// It returns an error if the key does not exist or conversion fails.
func (v *Engine) GetStringE(key string) (string, error) {
	value, err := v.getValueForConversion(key)
	if err != nil {
		return "", err
	}

	return cast.ToStringE(value)
}

// GetBoolE returns the value associated with key as a bool.
// It returns an error if the key does not exist or conversion fails.
func (v *Engine) GetBoolE(key string) (bool, error) {
	value, err := v.getValueForConversion(key)
	if err != nil {
		return false, err
	}

	return cast.ToBoolE(value)
}

// GetIntE returns the value associated with key as an int.
// It returns an error if the key does not exist or conversion fails.
func (v *Engine) GetIntE(key string) (int, error) {
	value, err := v.getValueForConversion(key)
	if err != nil {
		return 0, err
	}

	return cast.ToIntE(value)
}

// GetFloat64E returns the value associated with key as a float64.
// It returns an error if the key does not exist or conversion fails.
func (v *Engine) GetFloat64E(key string) (float64, error) {
	value, err := v.getValueForConversion(key)
	if err != nil {
		return 0, err
	}

	return cast.ToFloat64E(value)
}
EOF

gofmt -w "$TARGET"

echo "Added $TARGET"
echo
echo "Running Engine tests..."
go test ./viper

echo
echo "New file:"
git status --short -- "$TARGET"
