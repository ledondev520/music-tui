## Why

歌单曲目层级已有 `x` 移除单曲与 5 秒内 `u` 撤销（以及 `S`/`o`/`V`/`D` 顺序类操作的撤销），但用户想一次清空整个歌单曲目时只能逐首删除或删除歌单再重建。队列浮层、最近/最常播放、收听统计浮层都已有 `C` 清空 + `u` 撤销的模式；歌单曲目层级缺少对应的“清空曲目”动作。新增动作 `playlist.clear_tracks`，绑定 `C`（与其它浮层的清空键一致），清空当前歌单全部曲目并在 5 秒内可用 `u` 撤销恢复完整顺序。

## What Changes

- `internal/tui/keymap.go`：新增 `actionPlaylistClearTracks ActionID = "playlist.clear_tracks"`，绑定 `C`（`scopePlaylistTracks`）。
- `internal/tui/state.go`：`undoKind` 增加 `undoKindClear`（清空快照复用 `undoRemove.order`/`target`，目标为清空后的空序列）或在 `undoRemove` 上用现有 `undoKindOrder` 且 `target` 为空；选择新增 `undoKindClear` 以便撤销时用 `RewritePlaylistTracks` 恢复顺序并刷新计数。
- `internal/tui/context_playlist.go`：处理 `actionPlaylistClearTracks`：记录 `undoRemove{kind: undoKindClear, playlistID, order: 当前完整 ID 序列, target: nil, cursorID, expiresAt}`，清空 `plTracks`、清空歌单搜索过滤、状态栏显示 `Cleared %d tracks from %s`（本地化），返回 `cmdClearPlaylistTracks(pl.ID)`（`a.st.ClearPlaylistTracks` 后返回 `playlistTracksLoadedMsg` 刷新计数）。
- `internal/tui/context_playlist.go` `actionPlaylistUndo`：`undoKindClear` 时校验当前歌单为空（或与 `target` 匹配）后，用 `cmdRestoreClearedPlaylist(playlistID, order)` 调用 `st.RewritePlaylistTracks(playlistID, order)`？但被清空的曲目已不在 `playlist_tracks`，`RewritePlaylistTracks` 要求 `validSet`（当前歌单内有效曲目），不适用。改用逐个 `st.InsertTrackAt(playlistID, id, pos)` 或新增 store 方法 `RestorePlaylistTracks(playlistID, ids []string) error`（事务内先删后按序插入，仅接受曲库存在的曲目 ID）。新增 store 方法最干净。
- `internal/store/playlist.go`：新增 `RestorePlaylistTracks(playlistID string, ids []string) (int, error)`。
- `internal/tui/i18n.go`：`hint_playlist_clear`、`action_playlist_clear_tracks`、`playlist_cleared`、`playlist_clear_empty`（空歌单时提示或静默）。中文对应文案。
- 文档与测试：`go generate` 刷新 README 表格，golden help 更新，README 功能表补充；CHANGELOG；`internal/tui/playlist_clear_undo_test.go`。

## Impact

- Affected specs: playlist-management
- Affected code: internal/tui/keymap.go, internal/tui/state.go, internal/tui/context_playlist.go, internal/tui/actions_playlist.go, internal/tui/i18n.go, internal/store/playlist.go
