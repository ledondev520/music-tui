## 1. 实现

- [x] `internal/tui/keymap_display.go`：队列浮层 footer 移除 `actionQueueClear` 槽位，调整单项队列槽位。
- [x] 测试：队列 0/1/2+ 项时 footer chip 数在约束内且 Esc 最后；`go test -update-golden` 更新 queue golden。
- [x] 规格：`keybinding-system` 四层键位提示 MODIFIED。

## 2. 验证

- [x] `gofmt -l cmd internal` 无输出
- [x] `go vet ./...`、`go test ./...`、`go test -race $(go list ./... | grep -v internal/audio)`
- [x] `openspec validate fix-queue-footer-overflow --strict`
