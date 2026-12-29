## Why

歌单内联「添加曲目」面板（`renderAddTrackResults`）每帧都为 `a.plTracks` 中全部曲目构建一个 `map[string]bool` 用于 ✓ 标记（随后再合并 `addDelta`）。10k 曲目的歌单下每次渲染约多花 0.5ms、并产生约 1 万次分配，而实际只需查询可见的十几行。`handleAddTracksAction` 的切换也在每次按键时线性扫描整个 `plTracks`。

## What Changes

- 在 `OverlayState` 上缓存当前歌单曲目 ID 集合（按 `plTracks` 底层数组与长度判断失效，切片替换或清空即重建），提供 `playlistTrackSet()` 与 `playlistHasTrack(id)`。
- `renderAddTrackResults` 用缓存集合 + `addDelta` 判断 ✓ 标记，不再每帧重建整张 map。
- `handleAddTracksAction` 的 in-playlist 判断改用 `playlistHasTrack`。

## Capabilities

无行为契约变化（纯内部性能优化），标记 `skip_specs`。

## Impact

- 代码：`internal/tui/state.go`、`internal/tui/render_cache.go`（或 PlaylistState 相关文件）、`internal/tui/render_tab_playlist.go`、`internal/tui/keys_playlist.go`、`internal/tui/perf_bench_test.go`、`internal/tui/handlers_more_test.go`
- 基准：`BenchmarkRenderAddTracksPanel`（10k 曲库 10k 歌单曲目）由约 0.97ms / 1307 次分配降至约 0.50ms / 1262 次分配（与短歌单渲染持平）。
