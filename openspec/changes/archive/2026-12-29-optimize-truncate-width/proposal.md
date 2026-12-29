# Proposal

## Why

预览渲染热路径 `BenchmarkViewNormal10K` 每帧约 1.4ms、1676 allocs/op；CPU profile 显示 41% 时间在 `ansi.StringWidth`（grapheme 迭代）。`truncate()` 当前先 `strWidth(s)` 再逐 rune 调 `ansi.StringWidth(string(r))` 做宽度判断，对每个被截断的行有多余的逐 rune 分配。库内已引入的 `ansi.Truncate` 按 grapheme 处理 ANSI 与宽字符，可替代。

## What Changes

- `truncate(s, maxW)` 委托 `ansi.Truncate(s, maxW, "…")`；保底 `maxW <= 1` 返回 `"…"`、`strWidth(s) <= maxW` 原样返回。
- 行为保持：输出语义与现实现一致（ASCII/CJK/emoji 的截断宽度和省略号），现有 golden 快照应无变化。
- 新增 `truncate` 的边界单测；重跑基准并记录前后对比。

## Capabilities

无（纯实现优化，不改变行为契约）。

## Impact

- 仅 `internal/tui/render.go` 与 `internal/tui/*_test.go`。
