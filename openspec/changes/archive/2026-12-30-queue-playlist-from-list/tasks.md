## 1. 实现

- [x] 1.1 `internal/tui/keymap.go`: 新增 `queue.playlist_append`（`I`）与 `queue.playlist_play_next`（`H`）绑定（仅 `playlist.list`）；`go generate` 更新 README 生成表。
- [x] 1.2 `internal/tui/actions_playlist.go` / `keys_playlist.go` / `update.go` / `i18n.go`: 命令、消息、状态反馈与中英文案。

## 2. 测试与文档

- [x] 2.1 新增 `internal/tui/playlist_queue_test.go`（追加、下一首倒序入队、去重跳过、缺失曲目跳过、过滤态真实歌单、空歌单提示、全部已在队列提示、键位与 README）。
- [x] 2.2 README、CHANGELOG、golden；全套门禁（gofmt、generate、build、vet、test、race、golangci-lint）；规格校验与归档。
