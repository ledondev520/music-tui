# Proposal: optimize-queue-overlay-labels

## Why

`BenchmarkRenderQueueOverlay200` 仍为 245 allocs/op、约 58 µs/op。pprof 显示 47% 的分配来自 `renderQueueOverlay` 为队列全部 200 行预先把 `formatDuration` 结果存入 `timeLabels []string`（每行一个字符串对象），但浮层实际只渲染可见的约 25 行；另有 20% 来自浮层行渲染自身的 `strings.Builder` 扩容。缓存失效限制下这仍是每帧热路径，可消除不可见行的格式化与分配。

## What Changes

- `renderQueueOverlay`：时长列宽改为对全部显示行计算，但具体时长标签只在 `rowAt` 渲染可见行时按需用 `writeDuration` 写入行 builder（避免 `formatDuration` 的字符串分配），不再为不可见行构造字符串。
- 不改动任何可见输出：`queue_duration_test` 与 golden 保持逐字节一致。

### Non-Goals

- 不改变 `renderScrollableOverlayLazy` 的通用接口或其他浮层。
- 不修改版本号。

## Impact

- `internal/tui/render_overlays.go`：`renderQueueOverlay` 时长标签生成路径。
- 测试：现有 queue duration/golden 测试；性能基准对比。
