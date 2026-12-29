## Context

`cmdMoveTrack`/`cmdInsertTrackAt`/`cmdRemoveTrackFromPlaylist` 都通过 `openActionTestStore(t)` 建临时库；`handlePlaylist*Key` 需要 `testApp()` 并显式设置 `activeTab = tabPlaylist`、`depth`、`playlists`、`plTracks`、`mqPlRow`。

## Goals / Non-Goals

- Goals：验证 TUI 命令返回的消息字段与数据库持久化顺序；覆盖 nil store 分支；冒烟键位入口。
- Non-Goals：不改 handler 逻辑，不测试真实渲染像素。

## Decisions

- 对每个命令先执行 `cmd().(playlistTracksLoadedMsg)`，断言 `err == nil`，再用 `st.GetPlaylistTracks` 验证顺序。
- `handlePlaylistTracksKey` 按 `Esc` 返回歌单列表层（`depth == playlistDepthList`）。
- nil store 命令返回的 msg 结构（`playlistTracksLoadedMsg{playlistID: ...}`）字段为空，断言 `err == nil` 且 `len(tracks) == 0`。

## Risks / Trade-offs

- 低风险：仅新增测试。
