## 1. 实现

- [x] 1.1 `internal/tui/keymap.go`: `library.track_info` 绑定扩展到队列/最近/最常浮层作用域。
- [x] 1.2 `internal/tui/keys.go`、`queue.go`、`state.go`、`app.go`: 浮层信息目标捕获与优先级处理。
- [x] 1.3 `README.md`: 功能表/键位表刷新（`go generate ./...`）。

## 2. 测试与验证

- [x] 2.1 `internal/tui/overlay_track_info_test.go`。
- [x] 2.2 刷新帮助 golden；全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
