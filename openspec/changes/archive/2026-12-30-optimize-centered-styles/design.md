## Context

lipgloss 对单行 `s` 执行 `style.Width(w).Align(lipgloss.Center).Render(s)` 的语义（在 `len(s)` 显示宽度 ≤ `w`、无样式背景/前景时）：

- `alignTextHorizontal` 计算 `shortAmount = w - lineWidth`（若为正），`left = shortAmount/2`，`right = left + shortAmount%2`，输出 `left 个空格 + s + right 个空格`。
- 若 `s` 超宽，`cellbuf.Wrap` 会按宽度折行，此时语义较复杂，直接回退 lipgloss 样式最稳妥。
- 带前景色的行（`stylePlayerArtist`/`styleTime`/`styleControls`/`styleLyricNormal`/`styleDivider`）在 TrueColor 模式下输出 `leftSpaces + ANSI(fg,s) + rightSpaces`，其中左右空格不带色（lipgloss 的 `teWhitespace` 在没有背景色、没有 reverse 时不应用前景色？需验证——实测见测试）。
- Ascii 档位下不输出转义，只保留空格填充。

## Solution

```go
func centerPad(s string, w int) string        // no colour, equivalent to styleCentered
func centerPadStyled(s string, w int, fg string) string // foreground colour, falls back to lipgloss if s too wide
```

- `centerPad`: `strWidth(s) > w` 或含换行时回退 `styleCentered.Width(w).Render(s)`；否则 `left=(w-sw)/2`、`right=w-sw-left`，拼空格。
- `centerPadStyled`: 超宽或含换行时调用 `lipgloss.NewStyle().Foreground(lipgloss.Color(fg)).Align(lipgloss.Center).Width(w).Render(s)`；否则左右空格 + `ansiStyled(s, fg, "", false)`。
- 新增等价性测试覆盖超宽/恰好/奇数余量/ANSI 内容/Ascii 档位。
