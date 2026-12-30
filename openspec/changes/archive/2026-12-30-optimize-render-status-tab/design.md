## Context

`lipgloss.Style.Render` 对单行短文本的主要开销来自 `getLines`（对每行 `ansi.StringWidth`）、`cellbuf.Wrap`（即使宽度足够也逐 grapheme 迭代）、`alignTextHorizontal`（`strings.Split`），以及构造 `termenv.Style`。标签栏（2 个 tab 片段 + 宽度补齐）和状态栏（状态 chip + 若干 `❮键❯ 标签` 片段）每帧各调用多次。

## Solution

```go
func ansiStyled(s string, fg, bg string, bold bool) string
```

- 无前景/背景且不粗体：返回 `s`。
- 否则输出 `ESC[` + 属性（`1` 如粗体）+ `38;2;r;g;b` 如前景色 + `48;2;r;g;b` 如背景色 + `m` + `s` + `ESC[0m`。
- 仅当 `lipgloss.ColorProfile()` 不是 `termenv.Ascii` 时输出转义；否则返回 `s`（与 lipgloss 的 Ascii 档位行为一致）。不引入额外依赖，直接用 `parseHexStop` 解析颜色。
- 仅用于不含换行/制表符的已知短文本；**不**用于用户输入内容或可能多行的文本。

调用点：`renderTabBar` 的 active/inactive tab 文本与宽度补齐；`renderStatusBar` 的 `stateChipStr`、`retroChip`、`chipChip`、`queueChip`、`msgChip`、`styleStatusKey`、`styleStatusHintLabel`、`styleStatusLine`。

新增等价性测试比较与对应 `lipgloss.Style` 的 `Render` 逐字节一致（TrueColor / ANSI256 / ANSI 档位手工设置 renderer 测试）。
