// Copyright © 2014 Steve Francia <spf@spf13.com>.
//
// Use of this source code is governed by an MIT-style
// license that can be found in the LICENSE file.

package engine

import (
	"fmt"
	"strings"

	"github.com/kumo-go/status"
	"github.com/spf13/pflag"
)

// BindPFlags binds a full flag set to the configuration, using each flag's long
// name as the config key.
func BindPFlags(flags *pflag.FlagSet) status.Status {
	return v.BindPFlags(flags)
}

func (v *Engine) BindPFlags(flags *pflag.FlagSet) status.Status {
	return v.BindFlagValues(pflagValueSet{flags})
}

// BindPFlag binds a specific key to a pflag (as used by cobra).
// Example (where serverCmd is a Cobra instance):
//
//	serverCmd.Flags().Int("port", 1138, "Port to run Application server on")
//	Engine.BindPFlag("port", serverCmd.Flags().Lookup("port"))
func BindPFlag(key string, flag *pflag.Flag) status.Status {
	return v.BindPFlag(key, flag)
}

func (v *Engine) BindPFlag(key string, flag *pflag.Flag) status.Status {
	if flag == nil {
		return status.InvalidArgumentErrorf("flag for %q is nil", key)
	}
	return v.BindFlagValue(key, pflagValue{flag})
}

// BindFlagValues binds a full FlagValue set to the configuration, using each flag's long
// name as the config key.
func BindFlagValues(flags FlagValueSet) status.Status {
	return v.BindFlagValues(flags)
}

func (v *Engine) BindFlagValues(flags FlagValueSet) status.Status {
	if flags == nil {
		return status.InvalidArgumentErrorf("flag value set is nil")
	}

	var result status.Status = status.OkStatus()

	flags.VisitAll(func(flag FlagValue) {
		if !result.Ok() {
			return
		}
		result = v.BindFlagValue(flag.Name(), flag)
	})

	return result
}

// BindFlagValue binds a specific key to a FlagValue.
func BindFlagValue(key string, flag FlagValue) status.Status {
	return v.BindFlagValue(key, flag)
}

func (v *Engine) BindFlagValue(key string, flag FlagValue) status.Status {
	if flag == nil {
		return status.InvalidArgumentErrorf("flag for %q is nil", key)
	}
	v.pflags[strings.ToLower(key)] = flag
	return status.OkStatus()
}

// BindEnv binds an Engine key to an ENV variable.
// ENV variables are case sensitive.
// If only a key is provided, it will use the env key matching the key, uppercased.
// If more arguments are provided, they will represent the env variable names that
// should bind to this key and will be taken in the specified order.
// EnvPrefix will be used when set when env name is not provided.
func BindEnv(input ...string) status.Status {
	return v.BindEnv(input...)
}

func (v *Engine) BindEnv(input ...string) status.Status {
	if len(input) == 0 {
		return status.InvalidArgumentErrorf("missing key to bind to")
	}

	key := strings.ToLower(input[0])

	if len(input) == 1 {
		v.env[key] = append(v.env[key], v.mergeWithEnvPrefix(key))
	} else {
		v.env[key] = append(v.env[key], input[1:]...)
	}

	return status.OkStatus()
}

// MustBindEnv wraps BindEnv in a panic.
// If there is an error binding an environment variable, MustBindEnv will
// panic.
func MustBindEnv(input ...string) {
	v.MustBindEnv(input...)
}

func (v *Engine) MustBindEnv(input ...string) {
	if st := v.BindEnv(input...); !st.Ok() {
		panic(fmt.Sprintf("error while binding environment variable: %v", st))
	}
}
