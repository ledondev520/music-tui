## Why

歌单曲目层级有 `x` 删除当前选中单曲、`D` 去重、`C` 清空全部（上轮新增）与 `u` 撤销，但在长歌单中清理“当前曲目之后的所有曲目”（例如刚播完的队列式歌单、想去掉尾部试听曲目）仍然只能逐首按 `x`。成熟列表工具（Vim `dG`、nnn 批量删除、musicbee “Remove from here down”）普遍提供“删除光标及之后”的批量操作。新增歌单曲目动作 `playlist.remove_below`，绑定 `X`（与队列浮层 `X` 修剪缺失项的“大 X = 批量”语义一致），一次移除当前光标位置及其后所有曲目并可 `u` 撤销。

## What Changes

- `internal/tui/keymap.go`：新增 `actionPlaylistRemoveBelow ActionID = "playlist.remove_below"`，绑定 `X`（`scopePlaylistTracks`）。
- `internal/tui/context_playlist.go`：
  - `case actionPlaylistRemoveBelow`：定位当前选中曲目的真实索引 `realIdx`（通过 `playlistCursorTrackInfo`）；记录 `undoRemove{kind: undoKindTrim, playlistID, order: 移除前的完整 ID 序列, target: 移除后的 ID 序列, cursorID: 可选 anchor, expiresAt}`；本地更新 `plTracks` 为截断后的前缀（过滤中时清过滤）；持久化通过 `cmdTrimPlaylistFrom(pl.ID, realIdx)` 调用新 store 方法 `TrimPlaylistFrom(playlistID, position)`；状态栏 `Removed <N> tracks after <title>`。
  - `actionPlaylistUndo` 增加 `undoKindTrim` 分支：校验当前序列与 `undo.target` 一致（复用 `playlistOrderMatches`，但 `undoKindOrder` 要求 `len(order)==len(target)`；为 Trim 单独校验 `plTracks` 等于 `target`），从 `a.tracks` 按 `undo.order` 恢复完整列表并 `cmdRestoreClearedPlaylist`（上轮新增的 `RestorePlaylistTracks`，已能按序写回任意 ID 列表）。
- `internal/store/playlist.go`：新增 `TrimPlaylistFrom(playlistID string, position int) (int, error)`：删除 `position` 及之后（按 `position, rowid` 顺序）的 `playlist_tracks` 行，返回删除数量。
- `internal/tui/i18n.go`：`hint_playlist_remove_below`、`action_playlist_remove_below`、`playlist_removed_below` 中英文。
- 文档与测试：`go generate` 刷新 README 表格，golden help 刷新；README 功能表；CHANGELOG；`internal/tui/playlist_remove_below_test.go`。

## Impact

- Affected specs: playlist-management
- Affected code: internal/tui/keymap.go, internal/tui/context_playlist.go, internal/tui/actions_playlist.go, internal/tui/i18n.go, internal/store/playlist.go
