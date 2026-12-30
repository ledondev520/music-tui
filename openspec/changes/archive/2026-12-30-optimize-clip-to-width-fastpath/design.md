## Context

`clipToWidth(s, w)` 目前无条件调用 `lipgloss.NewStyle().MaxWidth(w).Render(s)`。`lipgloss.Style.Render` 每次调用都要构造样式、`getLines` 计算每行宽度、对齐与边框处理，并在 `maxWidth` 分支里 `strings.Split` + `ansi.Truncate` 再 `strings.Join`。头部行在宽终端下通常不需要裁剪，但每帧仍付出这套固定成本。

## Solution

在 `clipToWidth` 顶部加入快速路径：

```go
if w > 0 && !strings.ContainsAny(s, "\n\t\r") && strWidth(s) <= w {
    return s
}
return lipgloss.NewStyle().MaxWidth(w).Render(s)
```

- `strWidth` 对纯可打印 ASCII 已走 `len(s)` 快速路径，非 ASCII 走 `ansi.StringWidth`，与 `MaxWidth` 的宽度语义一致。
- 含换行/制表/回车的输入仍走原路径，避免擅自改变换行展开行为。
- `w <= 0` 时保守走原路径，由 `MaxWidth(<=0)` 原样返回（旧实现 `maxWidth > 0` 才截断）。
- 超宽行继续走 `MaxWidth`，截断以 grapheme 边界为准，逐字节一致。
