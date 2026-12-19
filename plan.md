# kconfig 剩余改造任务

- **仓库：** `kumo-go/kconfig`
- **分支：** `feat/viper_merge_dev`

## 1. Encoding 错误迁移

**文件：** `engine/encoding.go`

- [ ] `setINIDottedValue`：`error` 改为 `status.Status`
- [ ] 修改所有调用方
- [ ] 更新相关测试

## 2. File 错误迁移

**文件：** `engine/file.go`

- [ ] `exists`：`(bool, error)` 改为 `(bool, status.Status)`
- [ ] 修改所有调用方
- [ ] 更新相关测试

## 3. Watch 错误迁移与监听行为

**文件：** `engine/watch.go`

- [ ] 检查 Watch 公开接口和内部函数的错误返回类型
- [ ] 原生 `error` 统一改为 `status.Status`
- [ ] 统一内部错误构造和传播
- [ ] 检查 watcher 启动、运行及停止时的错误处理
- [ ] 检查 watcher 资源释放和重复启动行为
- [ ] 更新 Watch 相关测试

## 4. ConfigManager 自动更新

**文件：** `manager.go`

- [ ] 注册配置文件变化回调
- [ ] 文件变化后重新加载配置
- [ ] 文件变化后执行 `OnChange` 和 Trigger
- [ ] 加载成功后更新 `OnlineConfig`
- [ ] 加载失败时保留原有有效配置
- [ ] 重复加载时停止旧 watcher
- [ ] 防止旧 watcher 覆盖新配置
- [ ] 处理并发加载和配置变化
- [ ] 确保 watcher 正确释放

## 5. 测试与验收

- [ ] 更新 Encoding 相关测试
- [ ] 更新 File 相关测试
- [ ] 更新 Watch 相关测试
- [ ] 更新 ConfigManager 相关测试
- [ ] 全仓扫描原生 `error` 返回签名
- [ ] 全仓扫描原生 `error` 字段及错误实现
- [ ] 执行 `go test ./...`
- [ ] 执行 `go vet ./...`

## 6. 后续独立设计

**RemoteConfig**

- [ ] 独立设计 `RemoteConfig`
- [ ] 底层复用 `engineConfig`
- [ ] 单独确定 Remote 配置加载、监听及生命周期接口