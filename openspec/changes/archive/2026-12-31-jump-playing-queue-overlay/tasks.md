## 1. 实现

- [x] 1.1 `internal/tui/keymap.go`: `nav.jump_playing` 绑定扩展到队列/最近/最常浮层作用域。
- [x] 1.2 `internal/tui/queue.go`、`recent.go`、`top_played.go`: 浮层 `c` 跳到正在播放处理。
- [x] 1.3 `README.md`: 功能表/键位表刷新。

## 2. 测试与验证

- [x] 2.1 `internal/tui/jump_playing_overlay_test.go`。
- [x] 2.2 刷新帮助 golden 与 README 键位表；全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
