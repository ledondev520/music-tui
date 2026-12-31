## 1. 实现

- [x] 1.1 `internal/tui/state.go`、`actions_playlist.go`、`update.go`、`new_app.go`: 收藏集合缓存与加载/刷新。
- [x] 1.2 `internal/tui/render_tracklist_shared.go`: 行首收藏标记列（就绪时启用）。
- [x] 1.3 `README.md`: 功能表补充收藏标记说明。

## 2. 测试与验证

- [x] 2.1 `internal/tui/favorite_row_marker_test.go`。
- [x] 2.2 全套门禁；golden；CHANGELOG；归档；`openspec validate --all --strict`。
