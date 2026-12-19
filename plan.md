# kconfig 剩余改造任务

- **仓库：** `kumo-go/kconfig`
- **分支：** `feat/viper_merge_dev`

## 1. Encoding 错误迁移

**文件：** `engine/encoding.go`

- [x] `setINIDottedValue`：`error` 改为 `status.Status`
- [x] 修改所有调用方
- [x] 更新相关测试

## 2. File 错误迁移

**文件：** `engine/file.go`

- [x] `exists`：`(bool, error)` 改为 `(bool, status.Status)`
- [x] 修改所有调用方
- [x] 更新相关测试

## 3. Watch 错误迁移与监听行为

**文件：** `engine/watch.go`

- [x] 检查 Watch 公开接口和内部函数的错误返回类型
- [x] 原生 `error` 统一改为 `status.Status`
- [x] 统一内部错误构造和传播（`status.InternalWrap` / `ConfigFileNotFoundError`）
- [x] 检查 watcher 启动、运行及停止时的错误处理（启动错误同步返回 status，移除 `os.Exit(1)`）
- [x] 检查 watcher 资源释放和重复启动行为（新增 `UnwatchConfig`，重启前先停旧 watcher）
- [x] 更新 Watch 相关测试

## 4. ConfigManager 自动更新

**文件：** `manager.go`

- [x] 注册配置文件变化回调（`Config.OnFileChange` + `Observe` 内 fan-out）
- [x] 文件变化后重新加载配置（engine watchLoop 原地 `ReadInConfig`，回调即最新）
- [x] 文件变化后执行 `OnChange` 和 Trigger（`reloadFromWatch`）
- [x] 加载成功后更新 `OnlineConfig`
- [x] 加载失败时保留原有有效配置
- [x] 重复加载时停止旧 watcher（`stopObserveLocked` → `Unobserve`，阻塞至旧循环退出）
- [x] 防止旧 watcher 覆盖新配置（世代号 `observeGen` 过滤陈旧回调）
- [x] 处理并发加载和配置变化（manager `mu` 串行化 + 无锁环设计）
- [x] 确保 watcher 正确释放（`UnwatchConfig` 关闭 stop/Event 循环并 `watchWG.Wait()`）

## 5. 测试与验收

- [x] 更新 Encoding 相关测试（INI Decode/Encode、dotted key、行号报错）
- [x] 更新 File 相关测试（`file_test.go`：文件/目录/缺失/Stat 错误）
- [x] 更新 Watch 相关测试（启动错误、Unwatch、重启恰好一次、幂等）
- [x] 更新 ConfigManager 相关测试（自动重载、失败保留、重复加载停旧 watcher、并发）
- [x] 全仓扫描原生 `error` 返回签名
- [x] 全仓扫描原生 `error` 字段及错误实现
- [ ] 执行 `go test ./...`（用户约束：未执行）
- [ ] 执行 `go vet ./...`（用户约束：未执行）

**豁免清单（保留原生 `error`，属外部接口约束）：**

- `engine/remote.go` — 第 6 节 RemoteConfig 独立设计时迁移
- `engine/transfer.go:109` — `mapstructure.DecodeHookFunc` 外部接口签名
- `engine/logger.go:21` — `slog.Handler.Handle` 接口约束
- 测试中 pflag `Value.Set`（`engine_test_helpers_test.go:128`）— 外部接口
- `stringToStringConv`/`stringToIntConv` 内 `var err error` — 局部变量，非返回签名

**顺手迁移：** `engine/search.go` `readAsCSV` → `status.Status`（调用方丢弃语义不变）。

## 6. 后续独立设计

**RemoteConfig**

- [ ] 独立设计 `RemoteConfig`
- [ ] 底层复用 `engineConfig`
- [ ] 单独确定 Remote 配置加载、监听及生命周期接口
