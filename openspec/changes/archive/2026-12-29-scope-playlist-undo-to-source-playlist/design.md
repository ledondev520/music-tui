## Context

`playlistTrackCtx().OnExtraKeys` 中 `actionPlaylistUndo` 取 `a.undoRemove`，仅判断 `undo == nil || time.Now().After(undo.expiresAt)`，然后调用 `a.cmdInsertTrackAt(undo.playlistID, ...)`。外层 `playlistTracksLoadedMsg` 只会更新当前打开的 `currentPlaylist().ID`，因此跨歌单恢复会静默修改已离开的歌单且无可见反馈。

## Decisions

- 在 `actionPlaylistUndo` 中解析当前歌单 `pl := a.currentPlaylist()`；当 `undo.playlistID != pl.ID` 时，把该记录视为不可用（清除 `undoRemove`，提示 `undo_expired`，不发命令）。
- 不主动在切换歌单时清除 `undoRemove`：用户可能在 5 秒内回到原歌单撤销；按来源歌单匹配即可同时满足两侧。

## Risks / Trade-offs

- 与「返回后仍可撤销原歌单」的预期冲突时，以当前可见歌单为准更安全；规格已写明。
