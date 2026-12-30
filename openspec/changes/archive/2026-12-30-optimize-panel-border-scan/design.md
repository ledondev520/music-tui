## Context

当前快速路径包含两次遍历：

1. `panelBorderFits` 控制字节扫描一遍，再按行扫描一遍，每行结束时 `strWidth(line)`（含 ESC 的行走 `ansi.StringWidth` 的 grapheme 迭代）。
2. 拼装时对每行再 `strWidth(line)` 求显示宽度以补右侧空格。

## Solution

新增 `measurePanelLines(content string, innerW int) (widths []int, ok bool)`：

- 单遍逐字节扫描，维护当前行 `lineW`：
  - 可打印 ASCII（0x20–0x7E）`lineW++`；
  - ESC 后接 `[` 时解析 CSI 序列到最终字节，若为 `m` 更新 SGR 打开状态，序列本身宽 0；
  - `
` 时记录当前行宽度并重置 `lineW`、`styleActive`，检查行宽 `<= innerW` 且此前无打开的 SGR；
  - 其他 >= 0x80 字节：从当前位置到行尾（或下一个 ESC）的片段交给 `strWidth` 求宽后跳转；
  - 其余控制字节（含 `	`、``、DEL）返回 ok=false。
- 结束时同样检查最后一行与 SGR 状态。
- `renderPanelBorder` 使用返回的 `widths[i]` 补齐，仅在底部补空行时使用 `innerW`。

结果与旧实现判定条件一致；新增/保留等价性测试。
