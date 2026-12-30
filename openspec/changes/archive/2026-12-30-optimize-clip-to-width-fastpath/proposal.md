## Why

曲目列表/分组/歌单头部每帧都调用 `clipToWidth`，其实现为 `lipgloss.NewStyle().MaxWidth(w).Render(s)`：每次调用都会新建样式、切分并遍历整行计算宽度（即使整行早已在宽度内），是渲染热路径上重复出现的 lipgloss 开销之一。`clipOverlayRow` 已对浮层行加入同类快速路径，头部行仍走旧实现。

## What Changes

- `clipToWidth` 先检测简单单行与宽度：无换行/制表符/回车且显示宽度 `<= w` 时原样返回，否则退回 `lipgloss.NewStyle().MaxWidth(w).Render(s)`。对超宽或含 ANSI 的行，结果与旧实现逐字节一致。

## Capabilities

无行为变化，纯实现优化；不新增或修改行为规格。

## Impact

- 代码：`internal/tui/render.go`
- 不受影响：所有渲染输出（golden 快照逐字节一致）
