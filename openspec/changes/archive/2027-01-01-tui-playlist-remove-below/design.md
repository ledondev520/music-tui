## Context

`a.plTracks` 是当前歌单的曲目列表；`a.plFiltered` 非 nil 时显示的是过滤/搜索后的子集，`playlistCursorTrackInfo()` 返回光标曲目与其在 `a.plTracks` 中的真实索引。上轮为清空撤销新增了 `store.RestorePlaylistTracks(playlistID, ids)`（事务内删除现有行并按序插入曲库中存在的 ID），可直接用于恢复截断。`undoRemove` 已有 `kind` 字段（`undoKindRemove`/`undoKindOrder`/`undoKindClear`）和 `order`/`target` 快照。

## Decisions

1. **键位与语义**：`X` 在 `scopePlaylistTracks` 删掉光标真实索引之后（不含光标曲目）到列表末尾的全部曲目，光标保持在原曲目上；若歌单为空或无选中项则无操作。过滤态下先 `clearPlaylistSearch(false)` 再按真实索引截断，状态栏显示 `Removed %d tracks from %s`（复用 `playlist_removed_many`？新增 `playlist_removed_below`："Removed %d tracks from %s" 中文"已从 %s 移除 %d 首曲目"——直接用现有 `playlist_removed_detail` 语义按键 `playlist_removed_many` 是否存在需检查；新增独立键避免歧义）。
2. **撤销**：新 `undoKindTrim`。撤销在 5 秒内且 `playlistID` 匹配且 `len(a.plTracks)==len(undo.target)` 且逐项相等时生效；恢复时按 `undo.order` 从 `a.tracks` 查曲目构建 `plTracks`，光标回到原位置，状态栏 `playlist_order_restored`；返回 `cmdRestoreClearedPlaylist(playlistID, order)`（复用上轮 `RestorePlaylistTracks`）。
3. **Store**：`TrimPlaylistFrom` 在事务里按 `(position, rowid)` 取当前有效曲目 ID 序列（`orderedValidTrackIDs`），保留前 `position` 个，用 `DELETE FROM playlist_tracks WHERE playlist_id = ? AND track_id NOT IN (...)` 或直接删除后重插保留项；用后者与 `RestorePlaylistTracks` 一致，返回删除条数。`position <= 0` 清空全部；`position >= n` 不删除返回 0。
4. **测试**：`playlist_remove_below_test.go`：3 首曲目光标在第 2 首按 `X` 删掉后 2 首、状态栏文案、store 计数为 1；`u` 撤销恢复 3 首顺序与光标；过滤态截断；末尾光标与过期快照行为；`X` 不误触发队列浮层绑定（scope 隔离由 `Validate` 与既有 audit 测试保证）。
