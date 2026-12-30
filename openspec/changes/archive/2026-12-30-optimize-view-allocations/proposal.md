## Why

`BenchmarkViewNormal10K` 仍为约 0.25ms / 531 allocs / 116KB 每次渲染，分配 profile 显示主要来源是可见行的字符串拼接：`fitWidth`/`fitWidthLeft` 在宽度不足时 `s + strings.Repeat(" ", pad)` 产生两次分配，`rowMidText` 构建 `Album · Artist · Title` 的切片与 `strings.Join`，`trackRightColText` 拼接格式与时长，`strings.TrimRight(sb.String(), "\n")` 复制整块内容，以及 `clipToTerminal` 对整个输出 `strings.Split` 分配。

## What Changes

- `fitWidth`/`fitWidthLeft` 宽度不足时用单次 `strings.Builder` 预分配容量写入 `s` 与补齐空格，分配由 2 次降为 1 次（空串时直接 `strings.Repeat`）。
- `rowMidText` 改为一次性 `strings.Builder` 按需计算分隔符写入，去掉 `[]string` 切片与 `strings.Join`。
- `trackRightColText` 用 `strings.Builder` 预分配拼接，避免 `+` 产生两次字符串分配。
- `renderSharedTrackList` 写入每行时避免对整块内容做 `TrimRight` 再复制：行循环中每行末尾写 `\n` 后，`content` 直接取 `sb.String()[:len-1]`（不额外分配）。
- `clipToTerminal` 在没有任何行超宽时（常见情况）不构造 `strings.Split` 结果数组外的副本；先扫描判断是否需要截断，仅在需要时才切分。

## Capabilities

无行为变化，纯实现优化；不新增或修改行为规格。

## Impact

- 代码：`internal/tui/render.go`、`internal/tui/render.go`（rowMidText）、`internal/tui/filter_index.go`、`internal/tui/render_tracklist_shared.go`
- 不受影响：所有渲染输出（golden 快照逐字节一致）
