# **kconfig Observe 架构改造执行计划**

**仓库：** `kumo-go/kconfig`\
**分支：** `feat/observe_dev`\
**目标：** Engine 只负责字符串配置的解析、合并和查询；文件、远程配置的读取与变化观察统一交给 Observe；Manager 统一接收配置更新，并在业务处理成功后提交新标准配置。

## **一、目标架构**

```
                   配置来源
             ┌──────┼──────┐
             │      │      │
           文件    Etcd   Redis
             │      │      │
             └──────┼──────┘
                    ▼
                 Observer
                    │ Item
                    ▼
                  Manager
                    │
              候选配置解析
                    │
             Load / Update / Trigger
                    │
             全部成功后提交
                    │
                    ▼
          Observer.ApplyStandard
```

被动更新直接调用 `Manager.ReceiveItem`，不要求启动 Observer。

核心更新规则：

- `Item.Standard`：更新发起时所依据的旧配置内容。
- `Item.NewConfig`：准备更新的新配置内容。
- `ApplyStandard`：只有旧标准仍匹配时才能提交新标准。
- Manager 业务处理失败：不提交新标准，保留旧配置。

## **二、按模块执行的改造计划**

| 顺序 | 模块                                                              | 改造内容                                                                    |
| -- | --------------------------------------------------------------- | ----------------------------------------------------------------------- |
| 1  | `observe/types.go`                                              | 固定 Item、Receiver、Option、Observer 接口；将 `Boostrap` 更正为 `Bootstrap`；补齐接口注释 |
| 2  | `engine/transfer.go`                                            | 将配置输入统一改为字符串；移除 Engine 自行读取配置文件的入口                                      |
| 3  | `engine/file.go`                                                | 移除 Engine 内部的文件查找、路径搜索和文件存在性判断                                          |
| 4  | `engine/remote.go`                                              | 将远程配置读取、监听及 Provider 管理迁出 Engine                                        |
| 5  | `engine/engine.go`、`engine/engine_types.go`、`engine/options.go` | 清理文件和远程读取相关字段、选项及初始化逻辑                                                  |
| 6  | `engine_config.go`                                              | 将 `LoadFile` 的职责迁出；`LoadString` 改为直接调用字符串解析接口                           |
| 7  | `config.go`                                                     | 调整 Config 对外接口，清理文件读取入口及 Reader 输入接口                                    |
| 8  | `observe/local_file.go`                                         | 实现本地文件读取、Bootstrap、变化检测、Start、Stop                                      |
| 9  | `observe/etcd.go`                                               | 实现 Etcd 配置获取和变化观察                                                       |
| 10 | `observe/redis.go`                                              | 实现 Redis 配置获取和变化观察                                                      |
| 11 | `observe/observe.go`                                            | 实现 Observer 的标准配置管理、更新比较和提交机制                                           |
| 12 | `manager.go`                                                    | 实现 `observe.Receiver`，统一处理配置更新及成功后的标准配置提交                               |
| 13 | 测试                                                              | 调整 Engine 测试，新增 Observe、Manager 更新及并发测试                                 |
| 14 | 依赖与文档                                                           | 清理迁出后不再需要的依赖，更新公开 API 使用说明                                              |

## **三、具体改造内容与注意事项**

### **1. Engine：彻底移除配置来源职责**

当前 `engine/transfer.go` 同时承担了解析和文件读取。

需要调整：

| 当前 API / 实现                | 处理方式                     |
| -------------------------- | ------------------------ |
| `ReadConfig(io.Reader)`    | 改为 `ReadConfig(string)`  |
| `MergeConfig(io.Reader)`   | 改为 `MergeConfig(string)` |
| `ReadInConfig()`           | 删除                       |
| `MergeInConfig()`          | 删除                       |
| `getConfigType()`          | 不再从配置文件路径推断              |
| `getConfigFile()`          | 删除                       |
| `unmarshalReader()`        | 改为字符串解析                  |
| `MergeConfigMap()`         | 保留                       |
| `WriteConfigTo(io.Writer)` | 保留编码能力                   |

`engine/file.go` 中的 `findConfigFile`、`findConfigFileOld`、`findConfigFileWithFinder`、`searchInPath`、`exists` 均属于文件查找职责，应迁出。

`engine/engine_types.go` 中相应清理：

- `configPaths`
- `fs`
- `finder`
- `configName`
- `configFile`
- `experimentalFinder`
- `configPermissions`（如果文件写入也迁出）

`engine/options.go` 中清理与 Finder、文件路径有关的选项。

**需要特别处理格式类型：**

目前 `engineConfig.LoadString()` 通过 `detectConfigType(content)` 推断格式：

- `{` 判断 JSON；
- `[` 判断 TOML；
- 其他内容默认 YAML。

这种推断并不可靠。新架构必须明确配置格式的来源，不能继续依赖内容猜测。`Option.Uri` 可以提供文件扩展名，但无扩展名的远程地址仍需要明确格式配置。

### **2. Observe：实现真正的数据源观察器**

目前 `observe/` 只有接口文件，其他四个文件都是空壳。

建议实现如下：

| 文件                      | 负责内容                                   |
| ----------------------- | -------------------------------------- |
| `observe/observe.go`    | Observer 通用状态管理、Standard、ApplyStandard |
| `observe/local_file.go` | 本地文件 Bootstrap、读取、变化检测、Start、Stop      |
| `observe/etcd.go`       | Etcd 初始获取及 Watch                       |
| `observe/redis.go`      | Redis 初始获取及周期拉取或订阅                     |

通用状态管理必须保证：

1. `Standard()` 读取时加锁。
2. `ApplyStandard()` 在同一把锁内比较和赋值。
3. `item.Standard` 与当前 Standard 不相等时拒绝提交。
4. 更新成功后才替换 Standard。
5. `Stop()` 能够终止后台观察任务，并且可以安全重复调用。

Etcd 和 Redis 的具体客户端依赖、连接参数及 Watch 方式需要结合实现选型确定。当前 `go.mod` 没有 Etcd、Redis 客户端依赖，不能直接认为已有实现可复用。

### **3. Manager：统一配置更新入口**

当前 `manager.go` 的问题比较明确：

- `LoadConfigFile()` 直接调用 `Config.LoadFile()`。
- Manager 没有实现 `observe.Receiver`。
- 没有 Observer 字段及生命周期管理。
- `ObservedConfig` 在 `OnLoad` / `OnChange` 成功之前就被替换。

改造后：

| 方法                  | 职责                          |
| ------------------- | --------------------------- |
| `Bootstrap()`       | 获取 Observer 的初始字符串，完成首次配置加载 |
| `ReceiveItem(item)` | 接收新配置，执行解析、触发器处理及提交         |
| `Start()`           | 启动 Observer                 |
| `Stop()`            | 停止 Observer                 |
| `OnLoad()`          | 保留首次加载触发器语义                 |
| `OnChange()`        | 保留配置更新触发器语义                 |

`ReceiveItem()` 的执行顺序：

1. 检查配置更新是否基于当前 Standard。
2. 使用 `NewConfig` 创建候选配置。
3. 执行 `OnLoad` 或 `OnChange`。
4. 检查处理结果是否有效。
5. 调用 `Observer.ApplyStandard(item)`。
6. Apply 成功后，提交 `OnlineConfig` 和 `ObservedConfig`。

任意步骤失败，都不能提前替换 Manager 当前有效配置。

另外，Manager 持有 `observe.Observer` 即可；Observe 包不能反向依赖根 `kconfig` 包，避免循环依赖。

## **四、测试改造计划**

| 测试文件                                | 改造内容                           |
| ----------------------------------- | ------------------------------ |
| `engine/engine_config_file_test.go` | 删除文件读取测试，改为字符串解析测试             |
| `engine/file_test.go`               | 移除 Engine 文件查找测试               |
| `engine/finder_test.go`             | 移除 Finder 功能测试                 |
| `engine/finder_example_test.go`     | 移除旧 Finder 示例                  |
| `engine/engine_merge_test.go`       | 验证字符串合并                        |
| `engine/engine_unmarshal_test.go`   | 验证字符串解析和格式错误                   |
| `engine/engine_write_test.go`       | 验证编码输出接口                       |
| `engine_config_test.go`             | 调整 LoadString 和配置格式测试          |
| `config_manager_test.go`            | 验证首次加载、更新、失败回滚                 |
| 新增 `observe/observe_test.go`        | 验证 Standard、ApplyStandard、并发更新 |
| 新增 `observe/local_file_test.go`     | 验证文件初始化和变化检测                   |
| 新增 `observe/etcd_test.go`           | 验证 Etcd 获取和 Watch              |
| 新增 `observe/redis_test.go`          | 验证 Redis 获取和更新                 |
| 新增 `manager_observe_test.go`        | 验证 Receiver 和生命周期              |

## **五、执行顺序**

1. **第一阶段：确定接口边界**

   固定 Observe 接口及配置格式传递方式，明确 Engine 字符串 API，避免后续反复修改公开接口。
2. **第二阶段：改造 Engine**

   移除文件查找、文件读取、远程读取；完成字符串解析和合并。先让 Engine 独立通过测试。
3. **第三阶段：实现 Observe 通用机制**

   完成 Observer 状态管理、标准配置比较、提交和生命周期。
4. **第四阶段：实现数据源**

   先完成 LocalFile，再完成 Etcd、Redis。
5. **第五阶段：改造 Manager**

   实现 Receiver、Bootstrap、Start、Stop，修复配置提前提交问题。
6. **第六阶段：全仓库迁移和验证**

   清理旧 API 调用、更新测试、检查依赖和公开接口。

## **六、盘点中发现的三个需要明确的边界**

| 问题   | 当前情况                                                         | 处理原则                             |
| ---- | ------------------------------------------------------------ | -------------------------------- |
| 配置格式 | `Item` 没有 Type 字段，Engine 目前依赖 `SetConfigType`                | 必须明确格式从哪里传入，不能靠不可靠的内容推断          |
| 文件写入 | `engine/transfer.go` 还包含 `WriteConfig`、`SafeWriteConfigAs`   | 字符串编码保留；路径写入是否也迁出，需要按文件操作边界统一处理  |
| 远程实现 | `engine/remote.go` 有 Provider 抽象，但 Observe 的 Etcd/Redis 尚无实现 | 迁移时重新明确支持的 Provider，不照搬旧接口名称就算完成 |

**这份计划的范围是完整迁移，而不是在旧 Engine 上再包一层 Observer。** 最终应当做到：Engine 不知道配置来自文件还是远程；Observe 不负责配置业务处理；Manager 是唯一的更新接收和业务提交入口。