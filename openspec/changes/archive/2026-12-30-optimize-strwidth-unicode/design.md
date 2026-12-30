## Context

`ansi.StringWidth` 使用状态机解析 ANSI 序列，遇到非 ASCII 字节时调用 `uniseg.FirstGraphemeClusterInString` 按 grapheme 求宽。对于 UI 中常见的单宽字符（`·`、`…`、`•`、`—`、`–`、U+2500–U+259F 方框/块元素、U+2190–U+21FF 箭头、`❮❯`、U+E000–U+F8FF Nerd Font 私有区）以及 SGR 序列，这远比所需复杂。

## Solution

`strWidth` 单遍字节扫描：

- `0x20 <= b < 0x7f`：`w++`。
- `b == 0x1b`：必须是 `ESC [` + 参数 + 最终字节 `'m'` 的 SGR 序列，否则回退；序列不占宽。
- `b >= 0x80`：`utf8.DecodeRuneInString`；若解码失败或 `runeNarrowWidth(r)` 为 false 则回退，否则 `w++` 并跳过该 rune。
- 其他字节（C0 控制、DEL 等）：回退 `ansi.StringWidth(s)`。

`runeNarrowWidth` 只放行经过穷举测试确认 `ansi.StringWidth(string(r)) == 1` 且不会与相邻 rune 组合的区段。任何任意文本都会在遇到未知 rune/转义时安全回退，因此结果与旧实现一致。
