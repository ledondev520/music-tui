# Proposal: playlist-list-duration-column

## Why

歌单列表每行右侧只显示曲目数（`N tracks`），用户无法一眼看出各歌单的总时长来选择播放对象。成熟播放器（Apple Music、Spotify、cmus 歌单列表）在歌单列表通常显示「曲目数 + 总时长」。曲目数据与 `tracks.duration_ms` 已在同一查询可用，补一个汇总列成本低。

## What Changes

- `store.Playlist` 新增 `TotalDuration time.Duration`；`GetPlaylists` 的聚合查询同时 `COALESCE(SUM(t.duration_ms), 0)`，缺失曲目的孤儿行不参与（沿用 INNER JOIN 语义），空歌单为 0。`DuplicatePlaylist` / `RestorePlaylist` 等保留字段（默认 0，由列表加载刷新）。
- 歌单列表渲染：右侧计数列在该歌单 `TotalDuration > 0` 时显示 `<计数模板> · <时长>`（时长格式与队列总时长一致 `mm:ss` / `h:mm:ss`）；为 0 时保持原样（兼容既有快照与最小宽度）。`refreshPlListMaxColW` 计算列宽时计入时长后缀，保证对齐不截断。
- 规格：`playlist-management` 新增「歌单列表总时长」需求；README 功能表与歌单列表 golden 刷新。

## Capabilities

- `playlist-management`

## Impact

- `internal/store/playlist.go`、`internal/store/playlist_test.go`（新断言）、`internal/tui/render_tab_playlist.go`、`internal/tui/render_cache.go`、`internal/tui/golden_test.go`、`internal/tui/playlist_list_rows_test.go`（legacy 参考渲染同步）、`internal/tui/playlist_list_duration_test.go`（新）。
