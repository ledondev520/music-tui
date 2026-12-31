## 1. 实现

- [x] 1.1 `internal/tui/keymap.go`、`keys.go`: `library.like` 扩展到队列浮层并实现队列光标目标。
- [x] 1.2 `internal/tui/render_overlays.go`: 三个浮层行首收藏标记列与宽度计算。
- [x] 1.3 `README.md`: 功能表/键位表刷新。

## 2. 测试与验证

- [x] 2.1 `internal/tui/overlay_favorite_marker_test.go`。
- [x] 2.2 刷新 golden；全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
