## Context

`stylePanelBorder` 只有圆角边框与边框前景色，没有前景/背景/内边距/外边距。`Render` 对该样式的处理可以拆解为：

1. `cellbuf.Wrap(str, innerW, "")` 按宽度折行；
2. `alignTextVertical(str, Top, innerH, nil)` 在行数不足时于底部补空行，超出时不截断；
3. `alignTextHorizontal(str, Left, innerW, plainWhitespace)` 把每行用普通空格补齐到 `innerW`；
4. `applyBorder` 用边框前景色渲染顶边、底边与左右竖线。

对已经满足"每行宽度 ≤ innerW"的内容，第 1、3 步都是空操作，第 4 步只是用同一前景色渲染几个固定字形。快速路径直接完成 2–4 步，并用 lipgloss 渲染边框字形片段，保证不同色彩档位（TrueColor / ANSI256 / ANSI / Ascii）下转义序列与旧实现一致。

## Solution

```go
func renderPanelBorder(content string, innerW, innerH int) string
```

- 快速路径条件：`innerW > 0 && innerH > 0`，内容不含 `\t`、`\r`、除 ESC 外的 C0 控制字符，每一行 `strWidth(line) <= innerW`（`strWidth` 对纯 ASCII 走 `len(s)`，对含 ANSI/非 ASCII 的行委托 `ansi.StringWidth`，与 `getLines` 一致），且没有任何一行以未闭合的 SGR 样式结尾。lipgloss 的 `Wrap` 会在未闭合样式的换行处补 reset 并在下一行重新输出样式序列，此类内容回退原样式渲染以保证逐字节一致。
- 行数不足 `innerH` 时在底部补空行（对应 `alignTextVertical(Top)`）；行数超出不截断（与旧行为一致）。
- 顶/底边与竖线使用 `lipgloss.NewStyle().Foreground(lipgloss.Color(surface1)).Render(...)` 渲染，等价于 `styleBorder`。
- 任意条件不满足时回退原 `stylePanelBorder.Width(innerW).Height(innerH).Render(content)`。
