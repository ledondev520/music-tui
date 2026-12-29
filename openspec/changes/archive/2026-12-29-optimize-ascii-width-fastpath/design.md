## Context

`strWidth` 被 `truncate`、`padRight`、`padLeft`、行拼装与状态栏宽度预留等热路径频繁调用。`ansi.StringWidth` 对每个字节先查 `parser.Table.Transition`，遇到 UTF-8 才走 grapheme，纯 ASCII 也要付状态机成本。

## Goals / Non-Goals

- Goals：纯 ASCII 文本宽度计算零分配、单次字节扫描；行为与 `ansi.StringWidth` 逐字节等价。
- Non-Goals：不替换 `truncate` 的 grapheme 截断逻辑；不处理宽字符快速路径（非 ASCII 仍走库函数，保证与现有 golden 一致）。

## Decisions

- 快速路径条件限定为每个字节都在 `[0x20, 0x7e]`：ANSI ESC（0x1b）、换行、制表符、DEL（0x7f）及高位字节（≥0x80，UTF-8 多字节）全部回退，避免误判转义序列与宽字符。
- 单次循环，命中非 ASCII 即调用 `ansi.StringWidth(s)`，不做部分累加，保证语义完全一致。

## Risks / Trade-offs

- 低风险：纯函数优化，golden 渲染测试与 truncate 单测兜底。
