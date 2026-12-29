## Context

`render_overlays.go` 中只有这一处按字节索引切片做省略。`truncate` 已有 grapheme/ANSI 感知实现，但没有“保留尾部”的版本。

## Goals / Non-Goals

- Goals：任何输入下输出合法 UTF-8 且显示宽度 ≤ inputW；无 panic。
- Non-Goals：不改变输入框编辑态行为；不引入新的依赖。

## Decisions

- 新增 `ellipsizeTail(s string, maxW int) string`：先用 `strWidth(s) <= maxW` 返回原值；否则从尾部按 grapheme 累计宽度，取不超过 `maxW-1` 列的后缀，前缀 `"…"`。使用 `ansi.FirstGraphemeCluster` 保证宽字符与 emoji 不被切半。
- 将设置面板调用点替换为 `ellipsizeTail(val, inputW)`。

## Risks / Trade-offs

- 低风险：仅在设置面板浏览态显示层使用；golden 中的 ASCII 路径结果不变。
