# Design

- 复用第 363 轮引入的 `undoKindOrder` 快照（`playlistID`、`order`、`target`、`cursorID`、`expiresAt`）：`actionPlaylistMoveDown/MoveUp` 在调用 `cmdMoveTrack` 之前用 `playlistIDSequence(a.plTracks)` 记录移动前完整顺序（即使过滤生效也取完整歌单），用 `movedPlaylistOrder(order, t.ID, delta)` 计算移动后预期顺序作为 `target`；越界（`moved == nil`）时保持原有早退逻辑且不覆盖快照；否则写入 `a.undoRemove` 并保留现有光标跟随逻辑与 `cmdMoveTrack` 调用。
- `actionPlaylistUndo` 已支持 `undoKindOrder`：校验过期、来源歌单、当前 `plTracks` 序列等于 `target` 且 `order` 中曲目仍在，恢复顺序、重建过滤、将光标定位到 `cursorID`（被移动曲目）并发 `cmdReorderPlaylist` 持久化，状态栏显示 `playlist_order_restored`。
- 无需新增 i18n 键或键位表变化。

## Verification

- 新增 `internal/tui/playlist_move_undo_test.go`: J/K 移动后撤销恢复顺序 + 持久化 + 光标；连续移动只撤销最近一次；越界不覆盖快照；移动后再次移动/移除导致过期；过滤态移动撤销。
- 既有 phase4/playlist_shuffle/playlist_sort/playlist_reorder_undo 测试通过。
