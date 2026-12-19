# kconfig 剩余改造任务

- **仓库：** `kumo-go/kconfig`
- **分支：** `feat/observe_dev`

## 0. 已完成：错误体系迁移（feat/viper_merge_dev）

- [x] `engine/encoding.go`：`setINIDottedValue` 等迁移到 `status.Status`
- [x] `engine/file.go`：`exists` 迁移到 `(bool, status.Status)`
- [x] `engine/search.go`：`readAsCSV` 迁移到 `status.Status`
- [x] 全仓 `error` 扫描与豁免清单（remote/外部接口约束）

## 1. 已完成：删除 Engine Watch 全链路

Engine 回归纯配置引擎：只负责加载、解析、查询和修改，不负责配置变化的监控与通知。

- [x] `engine/watch.go`：整文件删除（WatchConfig/UnwatchConfig/OnConfigChange/watchLoop）
- [x] `engine/engine_types.go`：删除 watch 字段与 fsnotify/sync 依赖
- [x] `config.go`：`Config` 接口删除 `Observe`/`Unobserve`/`OnFileChange`
- [x] `engine_config.go`：删除 Watch 封装层（保留配置文件路径与读取能力）
- [x] `manager.go`：删除自动更新链路（`observeGen`/`reloadFromWatch`/`stopObserve`；`loadMu` 作为通用加载序列化保留）
- [x] 删除全部 Watch 相关测试（`engine_watch_test.go`、`engine_config_observe_test.go` 等）
- [x] `go.mod`：移除 `fsnotify` 依赖（手工编辑；`go.sum` 待下次 `go mod tidy` 刷净）
- [x] 删除前全仓调用点检查（含兄弟仓库，零外部依赖）

## 2. 待办：Observe 独立设计（新机制）

配置变化监控与通知职责由独立的 observe 机制承担，不再属于 Engine：

- [ ] 设计 observe 模块的对外接口（观察、回调、生命周期）
- [ ] 底层复用 `engineConfig` 的加载与解析能力
- [ ] 单独确定文件监听实现（fsnotify 由 observe 模块引入，不进 Engine）
- [ ] 与 `ConfigManager` 的 `OnChange`/Trigger 体系对接方式
- [ ] 并发与生命周期语义（停止、重复观察、旧观察失效）

## 3. 待办：测试与验收

- [ ] 执行 `go test ./...`
- [ ] 执行 `go vet ./...`
- [ ] `go mod tidy` 清理 `go.sum` 中 fsnotify 残留条目

## 4. 后续独立设计：RemoteConfig

- [ ] 独立设计 `RemoteConfig`
- [ ] 底层复用 `engineConfig`
- [ ] 单独确定 Remote 配置加载、监听及生命周期接口
