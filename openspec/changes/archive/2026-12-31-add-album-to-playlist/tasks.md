## 1. 实现

- [x] 1.1 `internal/tui/keymap.go`、`i18n.go`: `library.add_group_to_playlist`（`a`，`scopeGroup`）与文案。
- [x] 1.2 `internal/tui/groups.go`/`context_local.go`: 分组 `a` 打开带多曲目目标的添加浮层。
- [x] 1.3 `internal/tui/keys_overlays.go`、`actions_playlist.go`: 浮层多曲目目标支持与整组追加命令。
- [x] 1.4 `README.md`: 功能表补充。

## 2. 测试与验证

- [x] 2.1 `internal/tui/group_add_to_playlist_test.go`。
- [x] 2.2 刷新帮助 golden 与 README 键位表；全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
