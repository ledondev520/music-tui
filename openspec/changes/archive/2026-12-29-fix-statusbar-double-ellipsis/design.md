## Context

`truncate(s, maxW)` 在超宽时返回 `ansi.Truncate(s, maxW, "…")`，结果宽度 ≤ maxW 且以 `…` 结尾。状态栏调用点 `truncate(msgText, maxMsgW-1) + "…"` 是旧实现遗留的重复省略号。

## Decisions

- 直接调用 `truncate(msgText, maxMsgW)`：结果宽度 ≤ maxMsgW，与 `maxMsgW` 预留一致且只保留一个 `…`。
- 不加新 helper：调用点语义已清楚。

## Risks / Trade-offs

- 无。截断后消息多显示一列有效字符。
