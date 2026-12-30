## Context

每帧渲染的可见行数固定（面板高度决定，通常 ~24 行）。分配 profile：

- `fitWidth` 对 `s + strings.Repeat(...)` 每次产生两次堆分配；`fitWidthLeft` 同理。
- `rowMidText` 用 `var parts []string` 追加 2–3 个字符串后 `strings.Join(parts, " · ")`。
- `trackRightColText` 的 `t.Format() + " " + formatDuration(...)` 每次两次分配。
- `strings.TrimRight(sb.String(), "\n")` 当末尾确实有 `\n` 时 `TrimRight` 返回原串切片不分配？—— Go 的 `strings.TrimRight` 返回子串，不分配；但传参 `sb.String()` 不复制（Builder 完成后只读）。实际 profile 中 `strings.genSplit` 与 `WriteString` 为主。重点放在 `fitWidth`、`rowMidText`、`trackRightColText`、`clipToTerminal`。

## Solution

- `fitWidth`/`fitWidthLeft` 宽度不足时：

```go
var b strings.Builder
b.Grow(len(s) + (w - sw))
b.WriteString(s)
b.WriteString(strings.Repeat(" ", w-sw))
return b.String()
```

- `rowMidText`：`b.Grow(len(t.Album)+len(t.Artist)+len(title)+6)`，按需写分隔符 `" · "` 而非收集切片。
- `trackRightColText`：`strings.Builder` 预分配 `len(format)+1+5`。
- `clipToTerminal`：先快速扫描各行宽度；若均 `<= a.W` 直接返回原串；只有存在超宽行才 `strings.Split` 并截断。
