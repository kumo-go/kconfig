# kconfig

`kconfig` is a configuration management library for Go applications.

It provides a unified API for loading, accessing, and managing application configuration. It supports structured configuration files, environment variable overrides, nested configuration, and type-safe value access.

## Features

- **Configuration Loading**: Load application configuration from supported configuration sources.
- **Environment Variable Binding**: Explicitly bind environment variables to configuration keys using `BindEnv`.
- **Configuration Overrides**: Override configuration values through environment variables while retaining unspecified defaults.
- **Nested Configuration**: Access and resolve deeply nested configuration structures.
- **Type-Safe Access**: Read values through typed getters such as `GetString`, `GetInt`, and `GetBool`.
- **Configuration Helpers**: Use `ConfigHelper` for default values, conditional updates, panic-on-error access, and recursive resolution.
- **Unified Error Handling**: Use `status.Status` as the common error representation across configuration operations.
- **Go Struct Decoding**: Resolve configuration values and decode them into application-specific Go structs.

## Installation

```bash
go get github.com/kumo-go/kconfig
```

## Quick Start

Load a YAML configuration file and access its values:

```go
package main

import (
	"fmt"

	"github.com/kumo-go/kconfig"
)

func main() {
	conf := kconfig.NewConfig()

	st := conf.LoadLocalFile("config.yaml")
	if !st.Ok() {
		panic(st)
	}

	fmt.Println("Application:", conf.GetString("app.name"))
	fmt.Println("Port:", conf.GetInt("app.http.port"))
	fmt.Println("Debug:", conf.GetBool("app.debug"))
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

## Configuration Loading

`kconfig` provides configuration loading through its configuration management API.

A typical application configuration workflow consists of:

1. Create a configuration instance.
2. Load configuration from a source.
3. Bind environment variables when overrides are required.
4. Access configuration values through typed getters.
5. Decode resolved values into application structs when needed.

### Loading a Local File

```go
conf := kconfig.NewConfig()

st := conf.LoadLocalFile("config.yaml")
if !st.Ok() {
	panic(st)
}
```

The local file loader uses the default local-file observer.

## Environment Variables

Environment variables can be explicitly bound to configuration keys using `BindEnv`.

This allows applications to keep their default configuration in YAML while providing deployment-specific overrides through environment variables.

Example:

```go
conf.BindEnv("app.http.port", "APP_HTTP_PORT")
conf.BindEnv("app.database.host", "APP_DATABASE_HOST")
conf.BindEnv("app.database.password", "APP_DATABASE_PASSWORD")
```

Given the following YAML:

```yaml
app:
  http:
    port: 8080
  database:
    host: localhost
    password: default-password
```

Run the application with environment overrides:

```bash
APP_HTTP_PORT=9090 \
APP_DATABASE_HOST=192.168.1.10 \
APP_DATABASE_PASSWORD=production-secret \
go run .
```

The explicitly bound environment variables override their corresponding configuration values. Other values retain their YAML defaults.

## Configuration Access

The configuration API provides typed getters for accessing configuration values.

Common accessors include:

| Method | Return type |
|---|---|
| `GetRaw(key)` | `any` |
| `GetBool(key)` | `bool` |
| `GetInt(key)` | `int` |
| `GetFloat(key)` | `float64` |
| `GetString(key)` | `string` |
| `Exists(key)` | `bool` |
| `ContainPrefix(prefix)` | `bool` |
| `Sub(key)` | `Config` |

Example:

```go
name := conf.GetString("app.name")
port := conf.GetInt("app.http.port")
debug := conf.GetBool("app.debug")

if conf.Exists("app.database") {
	db := conf.Sub("app.database")
	_ = db
}
```

Typed getters provide a convenient way to access configuration values without manually asserting their types.

## ConfigHelper

`ConfigHelper` provides additional configuration operations on top of the core configuration API.

It is intended for application-level configuration handling without requiring changes to the underlying `ConfigCore` interface.

### Recursive Configuration Resolution

`Resolve` recursively resolves a configuration key and returns its configuration value as a Go value.

```go
helper := &kconfig.ConfigHelper{
	ConfigCore: conf,
}

resolved, st := helper.Resolve("app")
if !st.Ok() {
	panic(st)
}
```

The returned value can be decoded into a Go struct:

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

`Resolve` supports recursive resolution of nested map configuration values. Environment variable overrides are applied to the corresponding leaves, with supported values converted according to their original configuration types.

### Other Helper Operations

`ConfigHelper` also provides helper operations for common configuration tasks, including default values, conditional updates, and panic-on-error access.

Refer to the package API documentation for the exact method signatures and behavior.

## Error Handling

Configuration operations use [`status.Status`](https://github.com/kumo-go/status) as their common error representation.

Check the returned status with `Ok()`:

```go
st := conf.LoadLocalFile("config.yaml")
if !st.Ok() {
	// Handle configuration loading failure.
	panic(st)
}
```

This keeps configuration-related error handling consistent across the package.

## Examples

The [`examples`](examples) directory contains runnable examples demonstrating how to use `kconfig` in real applications.

### Available Examples

| Example | Description |
|---|---|
| [Environment Variables](examples/env) | Load YAML configuration, bind environment variables, and override individual values. |
| [Nested Configuration](examples/nested) | Resolve deeply nested configuration, apply environment overrides, convert value types, and decode Go structs. |

### 1. Environment Variables

**Source:** [`examples/env`](examples/env)

This example demonstrates how to:

- Load application configuration from a YAML file.
- Explicitly bind environment variables using `BindEnv`.
- Override individual configuration values through environment variables.
- Retain unspecified values from the original YAML configuration.
- Decode configuration into Go structs.

Run:

```bash
go run ./examples/env
```

Override configuration values:

```bash
APP_HTTP_PORT=9090 \
APP_DATABASE_HOST=192.168.1.10 \
APP_DATABASE_PASSWORD=production-secret \
APP_REDIS_HOST=192.168.1.20 \
APP_REDIS_PORT=6380 \
go run ./examples/env
```

### 2. Nested Configuration

**Source:** [`examples/nested`](examples/nested)

This example demonstrates:

- Multi-level YAML configuration structures.
- Environment variable binding at different nesting levels.
- Recursive configuration resolution using `ConfigHelper.Resolve`.
- Type conversion of supported environment variable overrides.
- Decoding resolved configuration into nested Go structs.
- Preserving YAML defaults when environment variables are not provided.

Run:

```bash
go run ./examples/nested
```

Override values at different nesting levels:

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

For example, `APP_HTTP_TLS_ENABLED=true` overrides `app.http_server.tls.enabled`, and the resolved value is converted to a Go `bool`.

### Running All Examples

Run individual examples from the repository root:

```bash
go run ./examples/env
go run ./examples/nested
```

The nested example also accepts a custom YAML configuration file path:

```bash
go run ./examples/nested ./path/to/config.yaml
```

## Documentation

- [Go Package Documentation](https://pkg.go.dev/github.com/kumo-go/kconfig)
- [GitHub Repository](https://github.com/kumo-go/kconfig)
- [Examples](examples)

## License

See [LICENSE](LICENSE).