## Context

`ansiStyled` 已通过等价性测试覆盖 TrueColor / ANSI256 / ANSI / Ascii 档位（含前景、背景、粗体组合与 termenv 截断算术）。以下样式都只含前景色（或前景+粗体）：

- `stylePanelTitle`: lavender + bold
- `styleTrackMeta`: overlay0
- `styleDivider`: surface1
- `styleSearchPrompt`: yellow + bold
- `styleOverlayTitle`: mauve + bold
- `styleOverlayKey`: lavender + bold
- `styleOverlayValue`: text
- `styleOverlayMuted`: overlay0

`layout.go` 的 `sync*InputWidth` 用 `strWidth(styleSearchPrompt.Render(...))` 只为量宽，可直接用 `strWidth(prompt)`（渲染后的转义序列不计宽）。

## Solution

- 逐处替换为 `ansiStyled(...)`；替换前检查输入是否可能含换行/制表符（表头/分隔线/chip/提示符均不含）。
- 删除不再引用的样式变量；`layout.go` 量宽直接用纯文本。
