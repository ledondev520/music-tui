## 1. 实现

- [x] 1.1 `internal/tui/tracklist_context.go`、`context_local.go`、`context_playlist.go`: `TotalDuration` 回调与实现。
- [x] 1.2 `internal/tui/render_tracklist_shared.go`、`i18n.go`: 头部计数后追加总时长，宽度/裁剪适配；新增 i18n key。
- [x] 1.3 `README.md`: 功能表补充头部总时长说明。

## 2. 测试与验证

- [x] 2.1 `internal/tui/track_list_duration_test.go`。
- [x] 2.2 刷新 golden；全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
