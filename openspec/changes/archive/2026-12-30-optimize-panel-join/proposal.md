## Why

正文布局每帧都用 `lipgloss.JoinHorizontal(lipgloss.Top, left, right)` 拼接左右面板，Mini Player/全屏/标签栏用 `lipgloss.JoinVertical(lipgloss.Left/Center, ...)`。lipgloss 的实现每次调用都 `strings.Split` 分配每行切片的底层数组，再用 `ansi.StringWidth` 逐行测量（即使纯 ASCII 行也走 grapheme 迭代器），profile 中 `JoinHorizontal` + `JoinVertical` 合计约占 `BenchmarkViewNormal10K` 的四分之一。

## What Changes

- 新增 `joinHorizontalTop(strs ...string)` 与 `joinVerticalLeft(strs ...string)` / `joinVerticalCenter(strs ...string)`：用 `strWidth`（ASCII 快速路径）测量行宽并用普通空格补齐，行为与 `lipgloss.JoinHorizontal(lipgloss.Top, ...)` / `lipgloss.JoinVertical(lipgloss.Left, ...)` / `lipgloss.JoinVertical(lipgloss.Center, ...)` 逐字节一致。
- 替换正文与浮层中的对应调用点。

## Capabilities

无行为变化，纯实现优化；不新增或修改行为规格。

## Impact

- 代码：`internal/tui/render.go` 及调用点
- 不受影响：所有渲染输出（golden 快照逐字节一致）
