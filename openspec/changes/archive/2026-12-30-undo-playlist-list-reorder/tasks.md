## 1. 实现

- [x] 1.1 `internal/store/playlist.go`: `PlaylistOrder` 与 `ReorderPlaylists`（含事务校验与持久化）。
- [x] 1.2 `internal/tui/state.go`: `undoPlaylistDelete` 增加 `kind`、`order`、`target`、`movedID`。
- [x] 1.3 `internal/tui/keys_playlist.go`、`actions_playlist.go`: 移动记录快照；`u` 处理删除/移动两种恢复；`cmdReorderPlaylists`。
- [x] 1.4 `internal/tui/i18n.go`: 更新 `action_playlist_undo_delete` 描述。

## 2. 测试与验证

- [x] 2.1 `internal/store/playlist_order_test.go`、`internal/tui/playlist_list_reorder_undo_test.go`。
- [x] 2.2 刷新帮助 golden 与 README 键位表；全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
