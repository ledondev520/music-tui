## Why

所有可滚动浮层（队列、帮助、信息、设置、添加歌单选择器等）通过 `renderScrollableOverlayLazy` 渲染，每行无论是否超宽都经过 `lipgloss.NewStyle().MaxWidth(innerW).Render(s)`；该调用会切分/逐行裁剪并分配新字符串。浮层大部分行本就由 `fitWidth`/`padRight` 等严格限制在 `innerW` 以内，却仍付出 lipgloss 渲染开销。

## What Changes

- `renderScrollableOverlayLazy` 的 `clipRow` 增加快路径：行内不含换行/制表符/回车且显示宽度不超过 `innerW` 时直接返回原字符串；其余情况回退到原有 `MaxWidth` 渲染，输出逐字节一致。
- 基准 `BenchmarkRenderQueueOverlay200` / `BenchmarkRenderAddToPlaylistOverlay` 记录前后数据。

## Capabilities

无行为变化，纯实现优化；不新增或修改行为规格。

## Impact

- 代码：`internal/tui/render_overlays.go`
- 不受影响：浮层内容与宽度约束、golden 快照
