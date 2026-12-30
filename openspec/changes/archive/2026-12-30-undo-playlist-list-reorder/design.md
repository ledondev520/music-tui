# Design

- `undoPlaylistDelete` 扩展：新增 `kind`（`undoListDelete` / `undoListMove`）与 `order []string`（移动前收藏之外各歌单的 ID 顺序，仅移动快照使用）及 `movedID`（被移动歌单 ID，用于光标定位）。删除快照沿用 `snapshot`/`expiresAt`。
- `Store` 新增 `PlaylistOrder() ([]string, error)`：按 `GetPlaylists` 同一排序返回除收藏外歌单 ID 顺序；`Store.ReorderPlaylists(ids []string) error`：校验 `ids` 恰好是当前收藏之外歌单 ID 集合（无重复、无未知、无缺失），按给定顺序写回 position（0..n-1），单事务持久化；空列表或无变化为 no-op。
- `actionPlaylistListMoveDown/Up`：在发出移动命令前记录 `order`（`a.playlists` 中收藏之外 ID 顺序，忽略过滤），执行 `cmdMovePlaylist`；`playlistsLoadedMsg` 成功后不覆盖移动快照。为避免依赖消息顺序，移动快照在 handler 内计算「移动后的顺序」作为 `target`，撤销时比较当前 `a.playlists` 收藏之外 ID 顺序等于 `target` 才恢复（`cmdReorderPlaylists(order, focusID=movedID)`）。
- `actionPlaylistUndoDelete` 改名语义不变但处理两种 kind：删除恢复走 `cmdRestorePlaylist`；移动恢复校验 `target` 后本地重排 `a.playlists`（保持收藏首位、重建列表过滤、光标定位到 `movedID`）并发出 `cmdReorderPlaylists` 持久化，状态栏 `playlist_order_restored`。
- 新删除快照覆盖移动快照（`playlistsLoadedMsg` 的 `deletedSnapshot` 赋值不变）；新移动快照覆盖删除快照。
- `i18n`：`action_playlist_undo_delete` 文案改为 "Undo delete or move  (5 seconds)" / "撤销删除或移动（5 秒内）"；帮助 golden 与 README 键位表刷新。

## Verification

- 新增 `internal/store/playlist_order_test.go`: `PlaylistOrder`/`ReorderPlaylists` 顺序、校验错误、收藏固定、幂等与空列表。
- 新增 `internal/tui/playlist_list_reorder_undo_test.go`: 移动撤销恢复顺序+持久化+光标；连续移动最新生效；后续移动/新建/删除后过期；超时/无记录；删除与移动快照互相覆盖；过滤态。
- 既有 `playlist_list_reorder_test.go`、`playlist_undo_delete_test.go` 通过。
