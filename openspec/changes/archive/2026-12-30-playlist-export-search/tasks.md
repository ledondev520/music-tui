## 1. 实现

- [x] 1.1 `internal/tui/keymap.go`: 新增 `actionPlaylistExportFiltered` 与 `W` 绑定（仅 `playlist.list`）；`go generate` 更新 README 生成表。
- [x] 1.2 `internal/tui/actions_playlist.go` / `keys_playlist.go` / `update.go` / `i18n.go`: 批量导出命令、消息与状态反馈。

## 2. 测试与文档

- [x] 2.1 新增 `internal/tui/playlist_export_filtered_test.go`（过滤态批量导出、未过滤等价单选导出、文件名冲突后缀、空结果与错误提示、键位与 README）。
- [x] 2.2 README、CHANGELOG、golden；全套门禁；规格校验与归档。
