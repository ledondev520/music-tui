# Design

- `undoRemove` becomes a general playlist undo snapshot with a `kind`: the zero value `undoKindRemove` keeps the existing removed-track restore (`trackID`, `position`, `title`, `cmdInsertTrackAt`). `undoKindOrder` stores `order` (full playlist track IDs before the operation), `target` (IDs after the operation, used to validate the playlist has not changed since) and `cursorID` (track selected before the operation). `expiresAt` and `playlistID` are shared by both kinds.
- A new `cmdReorderPlaylist(playlistID, ids)` persists an explicit order through the existing `Store.ReorderPlaylist` (exact-set validation, contiguous positions) and reloads tracks; `cmdSortPlaylist` is replaced by it.
- `actionPlaylistSort`: snapshot `order` (full list, even under a filter), `cursorID` and the sorted `target` before mutating state, then persist via `cmdReorderPlaylist`. The previous sort/shuffle snapshot is overwritten.
- `actionPlaylistShuffle`: shuffles the in-memory track slice with Fisher-Yates using an injectable `playlistShuffleRand` (default `rand.Intn`, same test hook style as `queueShuffleRand`), records the same order snapshot (`order` before, `target` after), clears the filter, resets the cursor to 0 and persists via `cmdReorderPlaylist`. `Store.ShufflePlaylist` stays as-is for the store API/tests.
- `actionPlaylistUndo`: after the existing expiry/playlist-scope checks, an order snapshot additionally requires the current `plTracks` ID sequence to equal `target` and every `order` ID to still be present; otherwise it clears the snapshot and reports `undo_expired` without issuing a command. On success it reorders `plTracks` back to `order`, restores the cursor to `cursorID` (clamped), syncs the marquee, reports `playlist_order_restored`, and returns `cmdReorderPlaylist(playlistID, order)`.
- `i18n`: new `playlist_order_restored` ("Restored track order" / "已恢复曲目顺序"); `action_undo` description becomes "Undo remove, shuffle or sort  (5 seconds)" / "撤销移除、重排或排序（5 秒内）", refreshing help goldens and the generated README table.

## Verification

- New `internal/tui/playlist_reorder_undo_test.go`: sort undo restores order + persists + cursor/title; shuffle undo restores exact order; two sorts undo only the latest; changed playlist (move/remove) expires; timeout and cross-playlist isolation; filtered selection cursor restore; snapshot overwritten by remove.
- Existing `playlist_shuffle_test.go`, `playlist_sort_test.go`, `phase4_test.go` pass unchanged in behaviour.
- Full gates.
