## 1. 实现

- [x] 1.1 `internal/tui/keymap.go`: `library.add_to_playlist` 绑定扩展到队列/最近/最常浮层作用域。
- [x] 1.2 `internal/tui/queue.go`、`recent.go`、`top_played.go`: 浮层 `a` 打开添加到歌单浮层（选中行目标、过滤态、缺失曲目处理）。
- [x] 1.3 `README.md`: 功能表说明与键位表刷新（`go generate ./...`）。

## 2. 测试与验证

- [x] 2.1 `internal/tui/overlay_add_to_playlist_test.go`。
- [x] 2.2 刷新帮助 golden；全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
