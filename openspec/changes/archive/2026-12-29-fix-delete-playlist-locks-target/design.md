## Context

`renderDeletePlaylistOverlay` 与 `handleDeletePlaylistAction` 均通过 `currentPlaylist()` 读取 `a.playlists[listCursor]`。新增 `deletePlaylistID` 与上一轮 `ovlTrackID` 采用相同思路。

## Decisions

- 打开确认浮层（`actionPlaylistDelete`）记录 `a.deletePlaylistID = pl.ID`。
- 新增 `App.playlistByID(id string) (store.Playlist, bool)` 查找辅助。
- 渲染使用 `playlistByID(a.deletePlaylistID)`，缺失时显示空字符串占位或用 `playlistDisplayName` 对零值（注意 `playlistDisplayName` 对空 ID 返回空名称）。
- 确认分支：`id := a.deletePlaylistID; a.activeOvl = overlayNone; a.deletePlaylistID = ""`；仅当 `id != "" && id != FavoritesPlaylistID` 时 `cmdDeletePlaylist(id)`；取消分支清空 ID。
- 若测试手工设置 `activeOvl = overlayDeletePlaylist` 未设置 ID，则回退到 `currentPlaylist()` 保持兼容。

## Risks / Trade-offs

- 无。
