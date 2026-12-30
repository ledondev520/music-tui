## Why

所有浮层（帮助、信息、设置、队列、添加到歌单、删除确认）都在 `renderScrollableOverlayLazy` 中经 `styleOverlayBox.Render(joinVerticalLeft(all...))` 与 `lipgloss.Place(a.W, a.H-topPad, Center, Center, box)` 渲染。`styleOverlayBox` 仅含圆角边框、边框前景色 `mauve` 与 `Padding(1, 2)`，输入为已裁剪到 `innerW` 的单行数组。每次渲染会跑 `cellbuf.Wrap`、`getLines`、对齐补齐和边框渲染，并再经 lipgloss `Place` 重新测量；`BenchmarkRenderQueueOverlay200` 仍约 0.5ms / 2.6k allocs。

## What Changes

- 新增 `renderOverlayBox(rows []string, innerW int) string`：按 `styleOverlayBox` 的几何（圆角边框 + 上下各 1 行、左右各 2 列内边距，行宽补齐到 `innerW`）直接拼装已着色边框与内边距行，跳过 lipgloss `Wrap`/`getLines`。
- 浮层居中改用已存在的 `centerBlock(box, a.W, a.H-topPad)`，去掉 `lipgloss.Place`。
- 输出逐字节一致（golden 的 help/info/settings/queue/add-to-playlist 快照验证）。

## Capabilities

无行为变化，纯实现优化；不新增或修改行为规格。

## Impact

- 代码：`internal/tui/render_overlays.go`、`internal/tui/render.go`
- 不受影响：所有渲染输出
