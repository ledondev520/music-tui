## 1. 实现

- [x] `internal/tui/keymap.go`：新增 `actionQueueMoveDown`/`actionQueueMoveUp` 常量与 `scopeOverlayQueue` 的 `J`/`K` 绑定。
- [x] `internal/tui/queue.go`：`handleQueueAction` 处理两个移动动作（交换相邻项、光标跟随、保持可见）。
- [x] `internal/tui/keymap_display.go`：队列浮层 footer 槽位加入移动动作，队列项少于 2 时隐藏。
- [x] 测试：队列移动交换顺序、边界无操作、光标跟随、footer 空/单项/多项提示；`go generate ./...` 更新 README。
- [x] 规格：`playback-queue` 队列面板、`keybinding-system` 最终键位映射 MODIFIED 增量。

## 2. 验证

- [x] `gofmt -l cmd internal` 无输出
- [x] `go vet ./...`、`go test ./...`、`go test -race $(go list ./... | grep -v internal/audio)`
- [x] `timeout 120 golangci-lint run ./...`
- [x] `openspec validate feat-queue-move-ops --strict`
