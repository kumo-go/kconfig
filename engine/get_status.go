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

package engine

import (
	"strings"

	"github.com/kumo-go/status"
	"github.com/spf13/cast"
)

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

// GetStringE returns the value associated with key as a string.
func (v *Engine) GetStringE(key string) (string, status.Status) {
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

// GetBoolE returns the value associated with key as a bool.
func (v *Engine) GetBoolE(key string) (bool, status.Status) {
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

// GetIntE returns the value associated with key as an int.
func (v *Engine) GetIntE(key string) (int, status.Status) {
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

// GetFloat64E returns the value associated with key as a float64.
func (v *Engine) GetFloat64E(key string) (float64, status.Status) {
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
