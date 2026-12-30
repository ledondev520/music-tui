## 1. 实现

- [x] 1.1 `internal/tui/context_playlist.go`: `actionPlaylistMoveDown/MoveUp` 记录 `undoKindOrder` 快照（越界不覆盖）。

## 2. 测试与验证

- [x] 2.1 `internal/tui/playlist_move_undo_test.go`。
- [x] 2.2 全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
