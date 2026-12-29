## Why

「添加到歌单」浮层（`renderAddToPlaylistOverlay`）在非新建态下预先为 `ovlPlaylists` 中全部歌单构建并样式化一行，再交给 `renderScrollableOverlay` 裁出可见窗口。上一轮已为队列浮层引入按需行渲染（`renderScrollableOverlayLazy`），但该浮层未接入：10k 歌单时单帧约 18ms、7 万次分配，渲染开销随歌单总数线性增长，而实际可见只有十几行。

## What Changes

- `renderAddToPlaylistOverlay` 的歌单选择列表改用 `renderScrollableOverlayLazy`，只对可见窗口内的歌单调用行构造函数。
- 空歌单列表仍显示原有空态行；选中/未选中样式、光标图标与内宽填充不变。

## Capabilities

无行为契约变化（纯内部渲染优化），标记 `skip_specs`。

## Impact

- 代码：`internal/tui/render_overlays.go`、`internal/tui/perf_bench_test.go`、`internal/tui/handlers_more_test.go`
- 新增 `BenchmarkRenderAddToPlaylistOverlay`：10k 歌单的选择浮层由约 18ms / 71437 次分配降至约 0.46ms / 1559 次分配。
