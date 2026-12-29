## Context

`scanDoneMsg` 目前只重建 `tracks`、过滤索引与分组脏标记；`playlistsLoadedMsg` 与 `playlistTracksLoadedMsg` 分别负责歌单列表计数与歌单曲目。歌单曲目列表加载后 `pendingTrackAnchor` 为 false 时保留 `trackCursor` 并 clamp，背景刷新不会重新锚定到播放曲目，符合现有行为。

## Decisions

- 在 `scanDoneMsg` 的 `msg.tracks != nil` 分支末尾（`if a.st != nil`）追加刷新命令：
  - `a.activeTab == tabPlaylist || len(a.playlists) > 0` 时附加 `a.cmdLoadPlaylists()`；
  - 若 `a.activeTab == tabPlaylist && a.depth == playlistDepthTracks` 且当前歌单 ID 非空，再附加 `a.cmdLoadPlaylistTracks(pl.ID)`。
- 返回 `tea.Batch(cmds...)`；无命令时保持 `return a, nil`，避免测试期望 nil 命令的断言变化（现有 `TestUpdateScanDoneWithStorePath` 期望 nil；该测试 `st` 非 nil 但 `playlists` 为空且当前 Local Tab，因此不会产生命令）。
- 不修改 `cmdSyncLibrary`：它在扫描时不依赖歌单数据。

## Risks / Trade-offs

- 重扫后至异步刷新返回前有短暂旧计数/旧曲目；与歌单增删的异步刷新模式一致。
