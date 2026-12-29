## 1. 实现

- [x] `internal/tui/keymap.go`：新增 `actionQueuePlaySel` 常量、`Enter` 绑定与文案键。
- [x] `internal/tui/i18n.go`：补齐 `action_queue_play_selected` 中英文。
- [x] `internal/tui/queue.go`：实现 `playSelectedQueueItem` 并在 `handleQueueAction` 处理动作。
- [x] `internal/tui/keymap_display.go`：队列浮层 footer 槽位加入播放动作（空队列仅关闭；单项不含移动）。
- [x] 测试：播放选中项移除前缀并播放、光标夹紧、关闭浮层；缺失曲目提示且不改队列；footer 提示；`go generate ./...` 更新 README 与 golden。
- [x] 规格：`playback-queue` 队列面板、`keybinding-system` 最终键位映射 MODIFIED 增量。

## 2. 验证

- [x] `gofmt -l cmd internal` 无输出
- [x] `go vet ./...`、`go test ./...`、`go test -race $(go list ./... | grep -v internal/audio)`
- [x] `timeout 120 golangci-lint run ./...`
- [x] `openspec validate feat-queue-play-selected --strict`
