# kconfig

`kconfig` is a configuration management library for Go.

It provides configuration parsing and access, configuration source discovery, change processing, and runtime configuration observation.

## Features

- **Configuration access** — unified read and write APIs through `ConfigCore`.
- **Configuration management** — load, process, save, and observe configuration through `Config`.
- **Configuration discovery** — find local configuration files by filename, path, or glob pattern.
- **Configuration identity** — identify configuration sources and infer formats from file extensions.
- **Change processing** — use triggers to process initial configuration and subsequent updates.
- **Runtime observation** — observe changes from local files, periodic file polling, HTTP, Redis, and etcd sources.
- **Status-based errors** — APIs return `status.Status` instead of exposing implementation-specific errors.

## Installation

```bash
go get github.com/kumo-go/kconfig
```

## Packages

| Package | Responsibility |
| --- | --- |
| `kconfig` | Configuration interfaces, management, loading, saving, and triggers |
| `kconfig/finder` | Local configuration file discovery |
| `kconfig/identity` | Configuration source identity, URI parsing, and format registration |
| `kconfig/observe` | Configuration source observation and update lifecycle |
| `kconfig/engine` | Underlying configuration engine |

## Configuration interfaces

The library separates configuration management from the configuration data itself.

### ConfigCore

`ConfigCore` is the mutable configuration interface. It provides typed access, loading, serialization, and mutation.

```go
type ConfigCore interface {
    ConfigViewCore

    View() ConfigViewCore
    LoadString(content string, configType identity.ConfigType) status.Status

    SetRaw(key string, value any)
    SetBool(key string, value bool)
    SetInt(key string, value int)
    SetFloat(key string, value float64)
    SetString(key string, value string)
}
```

`ConfigViewCore` provides read-only access to configuration values:

```go
type ConfigViewCore interface {
    Name() string

    GetRaw(key string) (any, status.Status)
    GetBool(key string) (bool, status.Status)
    GetInt(key string) (int, status.Status)
    GetFloat(key string) (float64, status.Status)
    GetString(key string) (string, status.Status)

    Exists(key string) bool
    Dump(configType identity.ConfigType) (string, status.Status)
    Type() identity.ConfigType
    ToString() string
    ContainPrefix(prefix string) bool
    Sub(key string) ConfigCore
    Clone() ConfigCore
}
```

### ConfigHelper

`ConfigHelper` provides convenience methods for conditional writes, including:

- `SetRawIfNotExists`
- `SetBoolIfNotExists`
- `SetIntIfNotExists`
- `SetFloatIfNotExists`
- `SetStringIfNotExists`
- `SetRawIfExists`
- `SetBoolIfExists`
- `SetIntIfExists`
- `SetFloatIfExists`
- `SetStringIfExists`

A concrete configuration implementation can embed `*ConfigHelper` and initialize its embedded `ConfigCore` with the implementation.

### Config

`Config` is the configuration manager. It maintains the background, online, and observed configuration instances, coordinates configuration loading, and manages the observer lifecycle.

The default global manager is available as `kconfig.GConfig`.

The default implementation can be created with:

```go
config := kconfig.NewEngineConfig("app")
```

## Loading configuration

### Load a local file

```go
package main

import (
    "fmt"

    "github.com/kumo-go/kconfig"
)

func main() {
    config := &kconfig.Config{
        Creator: kconfig.NewEngineConfig,
    }

    conf, st := config.LoadLocalFile("./config.yaml")
    if !st.Ok() {
        panic(st)
    }

    name, st := conf.GetString("app.name")
    if !st.Ok() {
        panic(st)
    }

    fmt.Println(name)
}
```

### Load using an Identity

`identity.Identity` describes a configuration source and its format.

`Config.LoadIdentity` accepts local-file identities:

```go
id, err := identity.NewIdentity("./config.yaml")
if err != nil {
    panic(err)
}

config := &kconfig.Config{
    Creator: kconfig.NewEngineConfig,
}

conf, st := config.LoadIdentity(*id)
if !st.Ok() {
    panic(st)
}
```

The package-level `kconfig.LoadIdentity` function uses the default global manager.

### Other loading sources

The manager also provides source-specific entry points:

| Method | Source |
| --- | --- |
| `LoadLocalFile` | Local file with filesystem notifications |
| `LoadPeriod` | Local file with periodic polling |
| `LoadHTTP` | HTTP configuration source |
| `LoadRedis` | Redis configuration source |
| `LoadEtcd` | etcd configuration source |

`LoadEtcd` additionally accepts the etcd endpoint list:

```go
conf, st := config.LoadEtcd(
    "etcd://cluster/config/app.yaml",
    endpoints,
)
```

The endpoint list is supplied separately from the configuration identity.

## Finding configuration files

The `finder` package provides local filesystem discovery. It does not manage configuration loading or remote sources.

### Find by filename

```go
ids, st := finder.FindFile("app", "./config")
```

When the filename has no extension, Finder searches using registered configuration extensions.

When the filename includes an extension, Finder searches for that exact filename.

### Find by exact path

```go
ids, st := finder.FindPath("./config/app.yaml")
```

### Find by glob pattern

```go
ids, st := finder.FindGlob("*.yaml", "./config")
```

Relative glob patterns are evaluated against the supplied search paths. Absolute patterns are evaluated directly.

If no search paths are supplied to `FindFile` or `FindGlob`, the current working directory is used.

### Finder results

All Finder methods return:

```go
[]identity.Identity, status.Status
```

The result behavior is:

| Matches | Result | Status |
| --- | --- | --- |
| No matches | Empty result | `NotFound` |
| One match | One identity | `OK` |
| Multiple matches | All matching identities | `OutOfRange` |

When multiple files match, the caller is responsible for selecting the identity to load.

Finder normalizes paths, removes duplicate results, and sorts results for deterministic output.

### Find and load

Finder and Config are independent packages of responsibility. The caller connects them:

```go
ids, st := finder.FindFile("app", "./config")
if !st.Ok() {
    panic(st)
}

conf, st := config.LoadIdentity(ids[0])
if !st.Ok() {
    panic(st)
}
```

For multiple matches, select the intended identity before calling `LoadIdentity`.

## Configuration triggers

Triggers allow an application to transform or merge configuration during loading and updates.

Implement `ConfigTrigger`:

```go
type ConfigTrigger interface {
    Prefix() string

    OnLoad(
        bgConf ConfigCore,
        loadConf ConfigCore,
        out ConfigCore,
    ) status.Status

    OnUpdate(
        onlineConf ConfigCore,
        loadConf ConfigCore,
        out ConfigCore,
    ) status.Status
}
```

Register triggers through `ConfigRegistry`:

```go
type ConfigRegistry interface {
    ConfigTriggers() []ConfigTrigger
}
```

The manager uses:

- `OnLoad` when the initial configuration is loaded.
- `OnUpdate` when an existing configuration receives an update.

If no triggers are registered, the manager clones the loaded configuration as the online configuration.

## Observing configuration changes

Loading a configuration establishes its initial state. Observation can then be started explicitly:

```go
conf, st := config.LoadLocalFile("./config.yaml")
if !st.Ok() {
    panic(st)
}

if st := config.StartObserve(); !st.Ok() {
    panic(st)
}

// Stop observation when required.
if st := config.StopObserve(); !st.Ok() {
    panic(st)
}
```

The observer lifecycle is:

1. Bootstrap the source and retrieve its initial content.
2. Parse and process the initial configuration.
3. Apply the initial content as the observer's standard state.
4. Start observation.
5. Process incoming updates through `Config.ReceiveItem`.
6. Commit an update only after it has been processed successfully.

`StopObserve` pauses observation. The assigned observer remains available for a subsequent `StartObserve`.

## Saving configuration

Save a configuration to a file:

```go
st := config.SaveConfigFile("./config.yaml", conf)
if !st.Ok() {
    panic(st)
}
```

The output format is determined by the file extension. If the extension does not identify a format, the configuration's current type is used.

## Status handling

Public operations return `status.Status` for consistent error handling.

```go
conf, st := config.LoadLocalFile("./config.yaml")
if !st.Ok() {
    // Handle the status.
    return
}
```

Use `st.Ok()` to check whether an operation succeeded. The returned status carries the operation result and error information.

## License

Apache License 2.0
