## Context

`lipgloss.Place(w, h, Center, Center, s)` 等价于先 `PlaceHorizontal(w, Center, s)` 再 `PlaceVertical(h, Center, ...)`：

- 水平：`gap = w - widest`；若 `gap <= 0` 原样返回；否则每行 `totalGap = gap + (widest - lineWidth)`，`split = round(totalGap/2)`，左侧 `totalGap-split` 空格，右侧 `split`。
- 垂直：`gap = h - lineCount`；若 `gap <= 0` 原样返回；否则 `split = round(gap/2)`，上方 `gap-split` 行、下方 `split` 行，每行是宽度等于结果最宽行的空格串。

调用方均未传 `WhitespaceOption`，默认空白字符为空格且不带颜色样式，因此可以直接用普通空格拼装。

## Solution

```go
func centerBlock(content string, w, h int) string
```

- 行宽用 `strWidth` 计算（纯可打印 ASCII 为 `len(s)`，与 `ansi.StringWidth` 结果一致；含 ANSI/CJK 时委托 `ansi.StringWidth`）。
- 水平与垂直补齐分别按上面的 `math.Round` 规则计算左右/上下空格数，保证与 lipgloss 逐字节一致。
- 新增等价性测试覆盖单行/多行、未超宽/超宽、ANSI、CJK、空串与极小宽高。
