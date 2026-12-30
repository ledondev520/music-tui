# Design

- 新增 `undoQueueMoveOp` 枚举值。`actionQueueMoveDown/MoveUp` 在交换前后记录快照：`kind: undoQueueMoveOp`、`ids` 为移动前完整队列顺序、`cursor` 为移动前真实光标在队列中的索引（`a.cursor` 是显示索引，需经 `queueIndexOf` 取真实索引）、`expected` 为移动后队列顺序，`expiresAt` 为 `now + queueUndoWindow`。越界（首项上移 / 末项下移）不改变队列也不记录快照。
- `undoQueueClear` 校验逻辑：`case undoQueueRemoveOp, undoQueueShuffleOp, undoQueueMoveOp: expired = !equalQueueIDs(a.ids, u.expected)`；恢复时沿用现有「恢复 ids + 重建过滤 + 光标定位（在过滤结果中找到恢复后的真实光标索引或夹紧）+ 显示 `queue_restored`」逻辑。现有移除/重排/清空行为不变。
- 无需新增 i18n 键或键位表变化（`hint_undo` / `action_queue_undo_clear` 复用）。

## Verification

- 新增 `internal/tui/queue_move_undo_test.go`: J/K 移动撤销恢复顺序与光标；连续移动只撤销最近一次；移动后再次移动/入队/移除导致过期；过滤态移动与撤销；越界移动不产生快照；已有清空/移除/重排撤销测试通过。
- 全套门禁。
