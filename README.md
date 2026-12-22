

<p align="center">
  <img src="assets/kumo_logo.svg" alt="Kumo" width="156" height="56">
</p>

# kconfig <img src="assets/favicon.png" alt="" width="28" height="28" valign="middle">

`kconfig` is a configuration library for Go applications.

A configuration value lives on one `ConfigCore`. Callers read it through a `ConfigView` and change it through a `ConfigWriter`. The manager keeps a background configuration and publishes an online configuration. A view is a read-only handle over that same configuration.

## Features

- **Load from a file**: Load YAML and other supported formats through `LoadLocalFile`.
- **Background and online**: Bind environment variables on the background configuration, then publish the loaded result as the online configuration.
- **Read and write split**: `ConfigView` exposes reads. `ConfigWriter` exposes writes, environment settings, and conditional updates.
- **Read-only handles**: `Background()`, `Online()`, and `Observed()` each return a `ConfigView` over the current configuration.
- **Environment overrides**: Bind keys with `BindEnv` before load. Unbound keys keep their file values.
- **Typed access**: `GetString`, `GetInt`, `GetBool`, `GetFloat`, slice getters, and `GetMap` return a value and a `status.Status`.
- **Resolution**: `Resolve` walks a subtree and converts environment overrides back to the original value types.
- **Struct decoding**: Decode a resolved value into an application struct.
- **Configuration triggers**: Validate and apply configuration changes before notifying the manager to publish the new online configuration.

## Installation

```bash
go get github.com/kumo-go/kconfig
```

## Quick Start

```go
package main

import (
    "fmt"

    "github.com/kumo-go/kconfig"
)

func main() {
    conf := kconfig.NewManager("background", "application")

    if st := conf.LoadLocalFile("config.yaml"); !st.Ok() {
        panic(st)
    }

    online := conf.Online()

    name, st := online.GetString("app.name")
    if !st.Ok() {
        panic(st)
    }

    port, st := online.GetInt("app.http.port")
    if !st.Ok() {
        panic(st)
    }

    debug, st := online.GetBool("app.debug")
    if !st.Ok() {
        panic(st)
    }

    fmt.Println("Application:", name)
    fmt.Println("Port:", port)
    fmt.Println("Debug:", debug)
}
```

Example configuration:

```yaml
app:
  name: kumo
  debug: false
  http:
    port: 8080
```

`NewManager` takes the background name and the online name. `LoadLocalFile` returns only a status. Read the published configuration from `Online()`.

## Read and Write

`ConfigCore` is the stored configuration. It implements both reads and writes.

`ConfigView` forwards reads, including `Resolve`, `Get*OrDefault`, and `Get*OrDie`. It does not expose a writer. `Sub` and `Clone` return a new `ConfigCore`, so changes to the result stay on that copy.

`ConfigWriter` forwards writes, `LoadString`, and environment settings. `View()` returns a read-only view of the same core. Conditional helpers such as `SetStringIfNotExists`, `SetStringIfExists`, and `GetAndSetString` live here.

The manager uses that split:

| Method | What it returns |
|---|---|
| `Background()` | Read-only view of the background configuration |
| `Online()` | Read-only view of the published configuration |
| `Observed()` | Read-only view of the last loaded input |
| `BackgroundWriter()` | Writer for the background configuration |

## Loading

Bind environment variables first, then load the file. `LoadString` copies the background environment settings into the loaded configuration.

```go
conf := kconfig.NewManager("background", "application")

conf.BindEnvOrDie("app.http.port", "APP_HTTP_PORT")
conf.BindEnvOrDie("app.database.host", "APP_DATABASE_HOST")
conf.BindEnvOrDie("app.database.password", "APP_DATABASE_PASSWORD")

if st := conf.LoadLocalFile("config.yaml"); !st.Ok() {
    panic(st)
}

online := conf.Online()
```

`BindEnv` binds a key to one or more environment variable names and returns a status. `BindEnvOrDie` panics with that status when the bind fails.

Given this file:

```yaml
app:
  http:
    port: 8080
  database:
    host: localhost
    password: default-password
```

run with overrides:

```bash
APP_HTTP_PORT=9090 \
APP_DATABASE_HOST=192.168.1.10 \
APP_DATABASE_PASSWORD=production-secret \
go run .
```

Bound variables replace the matching values. Every other key keeps the value from the file.

## Configuration Triggers

`ConfigTrigger` lets components validate and apply configuration changes.

Both initial loading and subsequent configuration changes follow the same process:

**Change → Apply → Notify**

1. **Change**: Call `ChangeValidate` on every matching trigger. If any validation fails, the operation is aborted and no trigger is applied.
2. **Apply**: After all validations succeed, call `Apply` on the matching triggers in registration order.
3. **Notify**: After all triggers finish applying, publish the new configuration as online and update the observed configuration.

```go
type ConfigTrigger interface {
    Prefix() string

    ChangeValidate(
        onlineConf ConfigView,
        loadConf ConfigView,
    ) status.Status

    Apply(
        onlineConf ConfigView,
        loadConf ConfigView,
    )
}
```

Triggers are selected by `Prefix()`. Only triggers matching the configuration changes are executed.

The new configuration is not published as online until all `Apply` calls have completed. If validation fails, the existing online and observed configurations remain unchanged.

Initial loading and subsequent changes use the same trigger execution process.

## Reading Values

Read through a `ConfigView`. Getters return the value and a status. A missing key or a type mismatch is a non-OK status.

| Method | Returns |
|---|---|
| `GetRaw(key)` | `any`, status |
| `GetBool(key)` | `bool`, status |
| `GetInt(key)` | `int`, status |
| `GetFloat(key)` | `float64`, status |
| `GetString(key)` | `string`, status |
| `GetRawSlice(key)` | `[]any`, status |
| `GetBoolSlice(key)` | `[]bool`, status |
| `GetIntSlice(key)` | `[]int`, status |
| `GetFloatSlice(key)` | `[]float64`, status |
| `GetStringSlice(key)` | `[]string`, status |
| `GetMap(key)` | `map[string]any`, status |
| `Exists(key)` | `bool` |
| `ContainPrefix(prefix)` | `bool` |
| `Sub(key)` | `ConfigCore` copy of the subtree |
| `Clone()` | `ConfigCore` copy |
| `Resolve(key)` | resolved value, status |

```go
online := conf.Online()

name, st := online.GetString("app.name")
if !st.Ok() {
    panic(st)
}

port := online.GetIntOrDefault("app.http.port", 8080)

if online.Exists("app.database") {
    db := online.Sub("app.database")
    _ = db
}
```

`Get*OrDefault` returns the fallback when the read status is not OK. `Get*OrDie` panics with that status. Slice getters and `GetMap` have the same `OrDefault` and `OrDie` forms. A missing key is `NotFound`. A value that cannot be converted is `InvalidArgument`. An empty slice or empty map is a successful read.

## Resolve and Decode

`Resolve` walks the value at a key. Environment overrides are converted to the type of the original configuration value.

```go
resolved, st := conf.Online().Resolve("app")
if !st.Ok() {
    panic(st)
}
```

Decode the result into a struct:

```go
type HTTPConfig struct {
    Port int `mapstructure:"port"`
}

type AppConfig struct {
    Name string     `mapstructure:"name"`
    HTTP HTTPConfig `mapstructure:"http"`
}

var app AppConfig
if err := mapstructure.Decode(resolved, &app); err != nil {
    panic(err)
}
```

`ResolveAll` resolves every setting, including environment overrides. `ResolveAllWithoutEnv` resolves the file values only.

## Writing Values

Writes go through a `ConfigWriter`. Every write returns a `status.Status`, including `SetString`, `SetInt`, `LoadString`, `BindEnv`, and the environment setters.

Slice and map writes match the getters. Each one also has `IfNotExists` and `IfExists`.

| Method | Value |
|---|---|
| `SetRawSlice` | `[]any` |
| `SetBoolSlice` | `[]bool` |
| `SetIntSlice` | `[]int` |
| `SetFloatSlice` | `[]float64` |
| `SetStringSlice` | `[]string` |
| `SetMap` | `map[string]any` |

A write replaces the previous value. The previous type is not checked. A nil slice or nil map is stored as nil.

```go
writer, st := conf.BackgroundWriter()
if !st.Ok() {
    panic(st)
}

if st := writer.SetString("app.name", "kumo"); !st.Ok() {
    panic(st)
}
if st := writer.SetIntIfNotExists("app.http.port", 8080); !st.Ok() {
    panic(st)
}
if st := writer.SetStringSlice("app.tags", []string{"api", "worker"}); !st.Ok() {
    panic(st)
}
```

`Set*IfNotExists` returns `AlreadyExists` when the key is present. `Set*IfExists` returns `NotFound` when the key is absent and does not create it. `GetAndSet*` returns the previous value, then writes the new one. A missing key is written and the previous value is the zero value with an OK status.

## Options

Process-wide write behavior is `kconfig.GConfigOption`. Set it once at startup, before any write:

```go
func init() {
    kconfig.GConfigOption = kconfig.ConfigOption{
        ImmutablePanic: true,
    }
}
```

The default is `ImmutablePanic: true`.

`ImmutablePanic` applies when a write reaches a configuration that has been marked immutable. The write does not change the configuration.

- `true`: the write panics with the `FailedPrecondition` status.
- `false`: the write returns that status to the caller.

`Get*OrDie` and `BindEnvOrDie` panic for a different reason: the read or bind itself failed. They do not consult `GConfigOption`.

## Error Handling

Operations report errors as [`status.Status`](https://github.com/kumo-go/status).

```go
st := conf.LoadLocalFile("config.yaml")
if !st.Ok() {
    panic(st)
}
```

## Examples

Runnable programs live in [`examples`](examples).

| Example | Description |
|---|---|
| [Environment Variables](examples/env) | Bind environment variables, load YAML, and read the online configuration. |
| [Nested Configuration](examples/nested) | Resolve a nested tree, convert override types, and decode a Go struct. |

### Environment Variables

Source: [`examples/env`](examples/env)

The example binds keys on the manager, loads `examples/env/config.yaml`, and calls `Online().Resolve("app")`.

```bash
go run ./examples/env
```

```bash
APP_HTTP_PORT=9090 \
APP_DATABASE_HOST=192.168.1.10 \
APP_DATABASE_PASSWORD=production-secret \
APP_REDIS_HOST=192.168.1.20 \
APP_REDIS_PORT=6380 \
go run ./examples/env
```

### Nested Configuration

Source: [`examples/nested`](examples/nested)

The example binds keys at several depths, resolves `app`, and decodes the result into nested structs. `APP_HTTP_TLS_ENABLED=true` overrides `app.http_server.tls.enabled` and is converted to a Go `bool`.

```bash
go run ./examples/nested
```

```bash
APP_NAME=kumo-production \
APP_HTTP_PORT=9090 \
APP_HTTP_TLS_ENABLED=true \
APP_DATABASE_HOST=192.168.1.10 \
APP_DATABASE_USERNAME=production \
APP_DATABASE_PASSWORD=production-secret \
APP_DATABASE_POOL_MAX_OPEN=100 \
APP_REDIS_HOST=192.168.1.20 \
APP_REDIS_PORT=6380 \
APP_LOGGER_LEVEL=debug \
APP_LOGGER_OUTPUT_PATH=/data/logs/app.log \
go run ./examples/nested
```

A custom file path is accepted as the first argument:

```bash
go run ./examples/nested ./path/to/config.yaml
```

## Documentation

- [Go Package Documentation](https://pkg.go.dev/github.com/kumo-go/kconfig)
- [GitHub Repository](https://github.com/kumo-go/kconfig)
- [Examples](examples)

## License

See [LICENSE](LICENSE).
