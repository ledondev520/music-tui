# Proposal: 队列浮层渲染热路径优化

## Why

`BenchmarkRenderQueueOverlay200` 每次渲染约 41µs、43 allocs，profile 显示 26% 时间花在 `App.trackPos` 的 map 查找：队列浮层每帧对每个条目做三次 `trackPos`（总时长统计、时长列宽度测量、可见行渲染），同一 id 的查找结果在单帧内完全不变；另外 `clipRowMeasured` 对每行调用 `strings.ContainsAny(s, "\n\t\r")` 与 `strWidth` 两次（measure 与 box 渲染），可避免重复扫描。

## What Changes

- 队列浮层在帧开始一次性构建 `id → *library.Track` 的结果表（按需大小，长度与 `a.ids` 相同），总时长、时长列、可见行渲染共用，消除每帧 O(3N) 的 map 查找。
- `overlayBoxRow` 已携带测量宽度时，`renderOverlayBoxRows` 复用，不再二次调用 `strWidth`/`hasOverlayControl`（验证现有实现是否已复用）。
- 行为逐字节不变（golden 不变），纯性能优化：`.openspec.yaml` 设 `skip_specs: true`。

## Capabilities

- （无行为变更，跳过 spec delta）

## Impact

- `internal/tui/render_overlays.go`、`render.go`；`BenchmarkRenderQueueOverlay200` 前后对比。
