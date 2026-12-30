# Design

## 存储

- `ReorderPlaylist(playlistID, ids)`：开启事务，`orderedValidTrackIDs(tx, playlistID)` 取当前有效曲目集合；校验 `len(ids) == len(valid)` 且无重复、全部属于有效集合（用 map 比对），否则返回错误并回滚；按 `ids` 顺序以预编译 `UPDATE playlist_tracks SET position = ? WHERE playlist_id = ? AND track_id = ?` 写入 0..n-1，提交。空歌单且 ids 为空为无操作。

## TUI

- `PlaylistState` 新增 `plSortOrder library.SortOrder`（零值即 `SortArtistAlbum`，不持久化）。
- 动作 `playlist.sort`（`o`，仅 `scopePlaylistTracks`，`groupObject`，`hint_sort` / `action_playlist_sort`），在 `playlistTrackCtx().OnExtraKeys` 处理：歌单为空或无有效曲目时无操作；`next := library.NextSortOrder(a.plSortOrder)`；记录当前选中曲目 ID；复制 `a.plTracks` 后 `library.SortTracks(sorted, next)`；若过滤生效先清除（`clearPlaylistSearch(false)`）；状态栏 `sort_status`；返回 `cmdSortPlaylist(pl.ID, ids)` 异步持久化并重载歌单曲目。排序方式在消息返回后仍保持（重载的 `playlistTracksLoadedMsg` 携带数据库位置顺序，调用方在结果消息中也设置 `sortOrder` 并重排，确保重载不改写已排序结果）。
- `cmdSortPlaylist(playlistID, ids)`：调用 `st.ReorderPlaylist`，然后 `GetPlaylistTracks`/`PlaylistTrackCount` 返回 `playlistTracksLoadedMsg`；失败时返回带 err 的消息，`Update` 显示 `playlist_load_error`。
- 重载消息到达时把 `plSortOrder` 保存在 `PlaylistState`，由消息处理刷新 `plTracks`（数据库顺序即排序后顺序）并让光标保持按曲目 ID 跟随（`pendingSortTrackID` 类似 `pendingTrackAnchor`，在 `playlistTracksLoadedMsg` 中映射为显示位置）。

## 备选方案

- 仅在内存中排序：重启后丢失，不符合“写回歌单”的预期，否决。
- 复用本地 `sortOrder`：会同时改变本地曲库排序，用户预期分离，否决。
