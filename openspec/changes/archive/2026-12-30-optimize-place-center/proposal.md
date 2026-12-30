## Why

Mini Player、迷你歌词、全屏播放器、空态占位与封面占位都用 `lipgloss.Place(w, h, Center, Center, content)` 居中。`lipgloss.Place` 会对内容的每一行调用两次 `getLines`（内部逐行 `ansi.StringWidth`，即使纯 ASCII 也走 grapheme 迭代器），并为每行分配 `strings.Repeat` 与 `termenv` 空白样式，是 `BenchmarkViewNormal10K` 中剩余的热点之一（Place/Lines 约 10%）。

## What Changes

- 新增 `centerBlock(content, w, h)`（等价于 `lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, content)` 的无样式空白版本）：每行先按 `strWidth` 量宽（纯 ASCII 走 `len(s)` 快速路径），一次完成水平居中补齐，再按行数做垂直居中补齐；结果与 `lipgloss.Place` 逐字节一致。
- Mini Player、迷你歌词、全屏播放器、分组空态与封面占位改用该辅助函数。

## Capabilities

无行为变化，纯实现优化；不新增或修改行为规格。

## Impact

- 代码：`internal/tui/render.go` 及调用点
- 不受影响：所有渲染输出（golden 快照逐字节一致）
