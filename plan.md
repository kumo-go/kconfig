# **kconfig Engine 旧文件管理机制清理实施计划**

**仓库：** `kumo-go/kconfig`\
**分支：** `feat/observe_dev`\
**目标：** 移除 Engine 内部旧的配置文件发现、读取和写入机制，将文件来源管理交给 Observer，将文件输出交给根包 Config；Engine 只负责配置内容的解析、合并和序列化。

这次不只是删除六个字段，而是一次 Engine 文件 I/O 职责剥离。建议分为 5 个阶段实施，每个阶段完成后都能独立验证。

## **一、最终职责边界**

**Observer：配置来源与文件读取**

LocalFile / HTTP / Redis / Etcd / Period 等来源，负责获取配置内容、观察变化。

**Engine：配置内容处理**

LoadString / ReadConfig / MergeConfig / MergeConfigMap / Serialize / WriteConfigTo。

**Config：对外配置管理**

LoadLocalFile 等加载入口，以及 DumpFile / SaveConfigFile 等文件输出入口。

最终 Engine 不再知道文件路径、文件系统、文件权限，也不再负责寻找配置文件。

## **二、分阶段实施清单**

### **阶段 1：清理 Engine 结构和文件发现机制**

| 文件                       | 变更                                                                                |
| ------------------------ | --------------------------------------------------------------------------------- |
| `engine/engine_types.go` | 删除 `configPaths`、`fs`、`finder`、`configName`、`configFile`、`configPermissions`      |
| `engine/engine.go`       | 删除上述字段对应的默认初始化                                                                    |
| `engine/finder.go`       | 删除 `Finder`、`Finders`、`WithFinder` 等旧发现接口                                         |
| `engine/file.go`         | 删除 `ExperimentalFinder`、路径查找、文件存在性检查等旧实现                                          |
| `engine/setter.go`       | 删除 `SetConfigFile`、`AddConfigPath`、`SetConfigName`、`SetFs`、`SetConfigPermissions` |

**验收：**

- Engine 不再包含六个旧字段。
- 不再存在 Finder 体系。
- 不再依赖 `absPathify` 等仅服务于文件发现的函数。
- ENV、Default、Override 等功能不受影响。

### **阶段 2：清理 Engine 文件读取入口**

| 接口                       | 处理        |
| ------------------------ | --------- |
| `ReadInConfig`           | 删除        |
| `MergeInConfig`          | 删除        |
| `ReadConfig(io.Reader)`  | 保留，明确配置类型 |
| `ReadConfigString`       | 保留        |
| `MergeConfig(io.Reader)` | 保留，明确配置类型 |
| `MergeConfigMap`         | 保留        |

关键改造：

1. `ReadConfig` 不再通过 `getConfigType()` 推断文件扩展名。
2. `MergeConfig` 不再依赖配置文件路径。
3. 配置格式通过 `SetConfigType` 或明确的参数指定。
4. Observer 提供的配置内容通过 `LoadString` 进入 Engine。

**验收：**

- Engine 不再有从文件系统读取配置的能力。
- Reader 和 String 解析能力完整保留。
- 不因删除文件路径推断而丢失格式解析能力。

### **阶段 3：清理 Engine 文件写入入口**

| 接口                         | 处理 |
| -------------------------- | -- |
| `WriteConfig`              | 删除 |
| `SafeWriteConfig`          | 删除 |
| `WriteConfigAs`            | 删除 |
| `SafeWriteConfigAs`        | 删除 |
| `WriteConfigTo(io.Writer)` | 保留 |
| `Serialize`                | 保留 |

同时处理：

- 删除 `writeConfig()`。
- 删除 `configTypeExtension()`（确认没有其他调用后）。
- 删除 `afero.Exists`、`afero.ReadFile`、`OpenFile` 等文件系统操作。
- 将 `os.FileMode`、文件路径相关依赖从 Engine 移除。

**验收：**

- Engine 不再直接创建、覆盖或检查文件。
- 序列化能力仍可输出到 Writer 或 String。
- 根包文件保存能力不受影响。

### **阶段 4：清理依赖、测试与兼容残留**

全仓扫描以下符号：

```
configPaths
configPermissions
configName
configFile
finder
Finder
Finders
ExperimentalFinder
WithFinder
SetConfigFile
AddConfigPath
SetConfigName
SetFs
SetConfigPermissions
ReadInConfig
MergeInConfig
WriteConfig
SafeWriteConfig
WriteConfigAs
SafeWriteConfigAs
getConfigFile
getConfigType
writeConfig
configTypeExtension
```

处理内容：

- 删除只服务于旧文件机制的测试。
- 将仍有价值的解析、合并、序列化测试迁移到内容级测试。
- 清理 `afero` 直接依赖（只有在全仓确认不再需要时才从 `go.mod` 移除）。
- 清理不再使用的 `os`、`filepath`、`slices`、`log/slog` 等导入。
- 检查公开 API 的引用方，避免遗漏其他 Kumo 仓库中的调用。

**验收：**

- 全仓旧符号扫描无残留。
- 不误删 ENV、KVStore、Flag、Default 等独立能力。
- 测试文件不再依赖旧文件查找机制。

### **阶段 5：完整验证**

建议执行：

```
gofmt -w .
go test ./...
go vet ./...
go mod tidy
git diff --check
```

再进行 API 和依赖专项检查：

```
rg -n 'configPaths|configPermissions|configName|configFile' .
rg -n 'Finder|Finders|ExperimentalFinder|WithFinder' .
rg -n 'SetConfigFile|AddConfigPath|SetConfigName|SetFs|SetConfigPermissions' .
rg -n 'ReadInConfig|MergeInConfig|WriteConfig|SafeWriteConfig|WriteConfigAs|SafeWriteConfigAs' .
rg -n 'afero' .
```

注意：最后一组 `afero` 检查是确认 Engine 不再依赖它，不代表要求整个仓库绝对没有该依赖。

## **三、最终 API 保留清单**

| API                 | 最终状态 | 职责          |
| ------------------- | ---- | ----------- |
| `LoadString`        | 保留   | 加载字符串配置     |
| `ReadConfig`        | 保留   | 从 Reader 解析 |
| `ReadConfigString`  | 保留   | 从 String 解析 |
| `MergeConfig`       | 保留   | 从 Reader 合并 |
| `MergeConfigMap`    | 保留   | 从 Map 合并    |
| `SetConfigType`     | 保留   | 指定配置格式      |
| `Serialize`         | 保留   | 序列化配置       |
| `WriteConfigTo`     | 保留   | 输出到 Writer  |
| `ReadInConfig`      | 删除   | 旧文件读取       |
| `MergeInConfig`     | 删除   | 旧文件合并       |
| `WriteConfig`       | 删除   | 旧文件写入       |
| `SafeWriteConfig`   | 删除   | 旧文件安全写入     |
| `WriteConfigAs`     | 删除   | 指定路径写入      |
| `SafeWriteConfigAs` | 删除   | 指定路径安全写入    |
| `Finder` 系列         | 删除   | 旧文件发现机制     |

## **四、执行顺序与交付方式**

| 顺序 | 工作项            | 交付物       |
| -- | -------------- | --------- |
| 1  | 全仓引用与调用链核查     | 符号引用清单    |
| 2  | 结构体和 Finder 清理 | 迁移脚本 A    |
| 3  | 文件读取 API 清理    | 迁移脚本 B    |
| 4  | 文件写入 API 清理    | 迁移脚本 C    |
| 5  | 测试、依赖与残留清理     | 迁移脚本 D    |
| 6  | 完整验证           | 测试结果与差异报告 |

脚本应放在仓库 `scripts/` 下，每个脚本执行前检查预期源码结构，执行后检查删除结果；遇到源码与预期不一致时立即退出，不做模糊替换。

**这次明确不处理 ENV API 改造，也不重构 Default、Flag、KVStore、优先级和配置合并逻辑。**

我的建议是：先完成阶段 1 的全仓引用核查，再生成完整的 A～D 脚本。不要直接从删字段开始，否则很容易出现编译错误后再到处补洞的情况。