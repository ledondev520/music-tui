## Context

现有 `lrc_test.go` 覆盖主路径；这里只补边界与错误分支，断言保持对现有行为（不改实现）。

## Goals / Non-Goals

- Goals：显式锁定解析器边界语义，降低后续改动回归风险。
- Non-Goals：不新增功能；不改解析器实现。

## Risks / Trade-offs

- 若发现实现与预期不符，优先按现有规格（`lyrics-providers` spec）判定是否为 bug，再决定是否在本 change 修复。
