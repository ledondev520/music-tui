## Context

`footerSlots[scopeOverlayQueue]` 当前为 `{actionQueuePlaySel, actionQueueMoveDown, actionQueueRemove, actionQueueClear, actionQueueClose}`；`footerHints` 对 0 项降至 `{close}`、1 项去掉 move 仍保留 4 个（play/remove/clear/close），对 >=2 项为 5 个，违反「浮层 footer SHALL 显示 2-4 个 chip」。

## Decisions

- 从队列浮层 footer 槽位移除 `actionQueueClear`（`C` 绑定仍保留在注册表并被帮助/README 列出）；多项队列 footer 变为 `{play, move, remove, close}`（4 个），单项为 `{play, remove, close}`（3 个），空队列 `{close}`（1 个，按现有空队列特例）。
- 更新规格的四层键位提示描述与场景。
- 更新 golden `queue.golden`。

## Risks

- `TestFooterEscLast` 仍通过（Esc 最后）；`TestEmptyQueueFooterOnlyClose` 仍通过；`footerHints` 长度断言新增测试覆盖。
