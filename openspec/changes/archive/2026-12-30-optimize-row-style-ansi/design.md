## Context

`styleTrackRowDefault = Foreground(subtext0)`：lipgloss 对只有前景色的样式不给填充空格上色（`teWhitespace` 只应用背景色），即输出 `ANSI(fg, line)` 包裹整行内容（行内已填充到 innerW，无额外填充）。
`styleTrackRowSelected = Background(surface0).Foreground(text).Bold(true)`：整行（含末尾空格）都被前景/背景/粗体包裹，等价 `ansiStyled(line, text, surface0, true)`。
`styleTrackRowPlaying = Bold(true)`：等价 `ansiStyled(line, "", "", true)`。
`styleTrackRowPlayingSelected = Background(surface0).Bold(true)`：等价 `ansiStyled(line, "", surface0, true)`。

注意 `ansiStyled` 当前按 fg,bg,bold 顺序输出，lipgloss 也按 bold, fg, bg 输出（`1;38;2;...;48;2;...`），一致；需测试验证 Ascii/ANSI256 档位回退。

## Solution

直接对曲目行使用 `ansiStyled(line, fg, bg, bold)`（仅当内容无换行/制表符；行由 fitWidth/pad 保证单行）。覆盖四种样式并加等价性测试（各色彩档位）。


## Result

`BenchmarkViewNormal10K`: ~0.33ms/712 allocs/op -> ~0.26ms/531 allocs/op; golden snapshots unchanged.
