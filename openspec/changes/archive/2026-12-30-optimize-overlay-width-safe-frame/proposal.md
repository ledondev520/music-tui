## Why

上一轮让主视图的已知全宽帧跳过了 `clipToTerminal`；浮层（帮助、信息、设置、
队列、删除确认、添加歌单）经 `renderScrollableOverlayLazy` 走 `centerBoxDirect`
居中时，每一行宽度同样精确等于 `a.W`（边框盒宽 boxW≤a.W，左右填充补足），
但 `renderUnclippedWidthSafe` 仍对这些帧返回 widthSafe=false，导致每帧浮层
渲染后还要做一次全帧逐行 `strWidth` 扫描。

## What Changes

- 在 `App` 上加 `frameWidthSafe bool` 渲染期标记（与 `framePlayback` 同类，
  仅渲染路径读写）。`renderUnclippedWidthSafe` 开头清零；
  `renderScrollableOverlayLazy` 走 `centerBoxDirect` 时置 true。
- `renderUnclippedWidthSafe` 的 overlay 分支返回 `a.frameWidthSafe`，使能
  跳过 `clipToTerminal`。

## Capabilities

无行为变化；输出字节一致（`skip_specs: true`）。

## Impact

- `internal/tui/app.go`（字段）、`internal/tui/render.go`、
  `internal/tui/render_overlays.go`。
- 浮层帧渲染跳过重复宽度扫描；golden 与浮层宽度测试不变。
