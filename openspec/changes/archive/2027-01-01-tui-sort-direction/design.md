# 设计

- `internal/library/sort.go`：`sortPrimaryCompare(order, a, b, desc bool)`；`SortTracks` 传 `false`；新增 `SortTracksDesc(tracks, order)` 传 `true`（`SortArtistAlbum` 时先 `SortByArtistAlbum` 再反转整片）。`SortYear`/`SortRecentlyAdded` 缺值分支不受 `desc` 影响（缺值恒在末尾）。
- `internal/tui/sort_order.go`：`App.sortDesc bool`；`cycleSortOrder` 保持；新增 `toggleSortDesc()`（只翻转 `a.sortDesc`、持久化 `store.KeySortDesc`、重新排序 `library.SortTracks` 或 `SortTracksDesc`、`rebuildTrackPos/groupsDirty/applyFilter/rebuildShuffleIDs`、保持光标 ID、状态栏 `sort_desc_asc/on/off`）；`resolveSortOrder()` 用于新加载曲库（`seedLibraryTracks` / `scanDoneMsg`）按 `sortDesc` 选函数。
- `store.KeySortDesc = "sort_desc"`，`ValSortDescYes = "1"` / `ValSortDescNo = "0"`；`restoredPrefs.sortDesc` 恢复。
- 队列：`QueueState` 增加 `queueSortDesc bool`；`actionQueueSortDesc` 在 `handleQueueAction` 中与 `actionQueueSort` 共用逻辑（`queueSort(desc bool)`），`undoQueueSortOp` 快照已含完整 `ids`，方向状态不回滚即可（下次 `o` 继续）。
- 歌单：`PlaylistState.plSortDesc bool`；`actionPlaylistSortDesc` 与 `actionPlaylistSort` 共用 `playlistSort(desc)` 并写入现有 `undoKindOrder`。
- 键位：`actionCycleSortDesc ActionID = "library.sort_desc"` 绑定 `O`，作用域 `scopeLocalTracks, scopeLocalGroups, scopeGroup`；`actionQueueSortDesc = "queue.sort_desc"` 绑定 `O`，`scopeOverlayQueue`；`actionPlaylistSortDesc = "playlist.sort_desc"` 绑定 `O`，`scopePlaylistTracks`；`groupObject` 优先级 45。
- i18n：`hint_sort_desc`、`action_sort_desc`、`action_queue_sort_desc`、`action_playlist_sort_desc`、`sort_desc_asc`、`sort_desc_on`、`sort_desc_off`。

## 文档职责

- 行为契约：`openspec/specs/library-browsing/spec.md`、`openspec/specs/keybinding-system/spec.md`。
- 用户文档：`README.md` 功能表与生成键位表。
- 变更记录：`CHANGELOG.md`。
