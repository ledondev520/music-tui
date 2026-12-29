## Context

`ovlPlaylists` 是打开浮层时的快照；`playlistsLoadedMsg` 只刷新 `a.playlists`。确认动作与 `playlist.new` 都调用 `a.cursorTrack()` 获取当前光标曲目。

## Decisions

- 在 `playlistsLoadedMsg` 的成功分支中，若 `a.activeOvl == overlayAddToPlaylist`，则更新 `a.ovlPlaylists = msg.playlists`，夹紧 `a.ovlPlCursor` 并调用 `a.keepOvlCursorVisible()`。
- `ovlTrackID` 在打开浮层及 `playlist.new` 分支中赋值；新增 `ovlTrack()` 辅助按 ID 查找完整曲库曲目，确认/新建只用它；`closeOverlay` 时清空 `ovlTrackID`。
- 备选：渲染时始终读取 `a.playlists`——浮层内可能有新建歌单后的临时列表，统一用快照 + 消息同步更简单且不改渲染路径。

## Risks / Trade-offs

- 若曲目在浮层打开期间从曲库被移除，确认时会关闭浮层且不添加，符合预期。
