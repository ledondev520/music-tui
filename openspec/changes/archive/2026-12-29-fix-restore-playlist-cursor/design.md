## Context

`restorePreferences` 只在 `last_active_tab == tabPlaylist` 且 `playlist_depth == tracks` 时读取 `listCursor`、`trackCursor` 与 `playlistID`。`playlistsLoadedMsg` 到达后调用 `maybeRestorePlaylistTracks`；当前实现只用 `playlistID` 判断存在性，不更新 `listCursor`。

## Goals / Non-Goals

- Goals：恢复歌曲、光标与当前歌曲三者一致。
- Non-Goals：不改持久化键或 `saveSession`；不改变正常运行时进入歌单的行为。

## Decisions

- `maybeRestorePlaylistTracks` 遍历 `a.playlists` 找到 `ID == restorePlaylistID` 的下标，赋值给 `a.listCursor` 并返回 `cmdLoadPlaylistTracks(plID)`；未找到时 `depth = playlistDepthList`、夹紧 `listCursor` 并清空 `restorePlaylistID`，不加载曲目。
- 备选：仅比较 `a.currentPlaylist().ID == restorePlaylistID`——排序/删除后光标错位仍是错位显示，根因未解决，否决。

## Risks / Trade-offs

- 歌曲被删除后用户回到歌单列表层而非停在不存在的歌曲页，符合规格现有的「不加载曲目」语义。
