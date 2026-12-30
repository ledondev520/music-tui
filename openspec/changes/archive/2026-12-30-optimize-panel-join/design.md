## Context

lipgloss 的 `JoinHorizontal` / `JoinVertical` 语义：

- `JoinHorizontal(Top, blocks...)`：把每个 block 按 `\n` 切成行，取各 block 最宽行宽 `maxWidths[j]`；为高度不足的 block 在底部补空行；逐行拼接，每行后补 `maxWidths[j] - ansi.StringWidth(line)` 个空格。
- `JoinVertical(Left/Center, blocks...)`：取所有行最大宽度 `maxWidth`；逐行写 `line`，Left 在尾补 `maxWidth - lineWidth` 个空格；Center 当 `w > 0` 时 `right = round(w/2)`、`left = w - right`，左右补空格。

## Solution

`join.go` 风格辅助函数（放在 `internal/tui/render.go`）：

```go
func joinHorizontalTop(blocks ...string) string
func joinVerticalLeft(blocks ...string) string
func joinVerticalCenter(blocks ...string) string
```

- 行宽全部用 `strWidth`（纯可打印 ASCII 走 `len(s)`，其余委托 `ansi.StringWidth`，与 `getLines` 结果一致）。
- 用 `strings.Split` 一次拿行数组，但避免重复测量；补齐只写空格串。
- 新增等价性测试，与 lipgloss 输出逐字节比对（含空串、多行高度不等、ANSI、CJK、奇数补齐）。
