## Context

`styleOverlayBox = lipgloss.NewStyle().Border(RoundedBorder()).BorderForeground(lipgloss.Color(mauve)).Padding(1, 2)`，无前景/背景色、无对齐/宽度。

对宽度均为 `innerW`（或更短，`lipgloss` 会补齐到最宽行）的单行行数组，其渲染结果是：

1. 顶边：`mauveStyle("╭" + "─"*innerW + "╮")`（宽度 = 内宽 + 左右 padding 共 4：`renderHorizontalEdge` 的 `width` 是 `getLines` 的最大行宽 + 左右边框宽度；applyBorder 在 padding 之后调用，所以总内宽 = innerW + 4）。
2. 顶 padding 行：`mauveStyle("│")` + 4+innerW 个空格 + `mauveStyle("│")`。
3. 每行：`mauveStyle("│")` + `"  "` + 行内容补齐到 `innerW` + `"  "` + `mauveStyle("│")`。
4. 底 padding 行同 2，底边同 1。

（注意 `styleOverlayBox.Render` 对每行先做 `cellbuf.Wrap(str, innerW+4)`，因行宽 ≤ innerW < innerW+4 不会折行；`alignTextHorizontal` Left 补齐到最宽行宽后 applyPadding 左右各加 2 空格。）

## Solution

```go
func renderOverlayBox(rows []string, innerW int) string
```

- 计算 `widest = max(strWidth(row))`，若某行超宽或含制表/回车，回退 `styleOverlayBox.Render(joinVerticalLeft(rows...))`。
- 顶/底边框与竖线用 `lipgloss.NewStyle().Foreground(lipgloss.Color(mauve)).Render(...)` 或缓存（参照 `borderEdgesFor` 的做法按 profile+w 缓存 mauve 版本）。
- 居中：`centerBlock(box, a.W, a.H-topPad)` 与 `lipgloss.Place(..., Center, Center, box)` 等价（已有测试固定 `centerBlock` 等价性且调用默认空格 whitespace）。


## Result

`BenchmarkRenderQueueOverlay200`: ~467µs/2646 allocs -> ~87µs/212 allocs; `BenchmarkRenderAddToPlaylistOverlay`: ~266–334µs -> ~50–62µs. Golden snapshots unchanged.
