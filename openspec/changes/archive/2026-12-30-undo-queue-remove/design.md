# Design

- 扩展 `undoQueueClear`：新增 `kind undoQueueKind`（`undoQueueClearOp` / `undoQueueRemoveOp`）与 `expected []string`（对 remove 快照，记录移除后的队列内容用于判定队列是否仍处于可撤销状态）。
- 抽出 `snapshotQueueUndo(kind)`：复制 `a.ids`、真实光标 `a.queueIndexOf(a.cursor)`（负值夹紧 0）、`expiresAt = now+queueUndoWindow`，对 remove 在移除后再写入 `expected`。
- `queue.remove`：在移除前 snapshot；移除完成后设置 `expected`；若过滤生效仍按现有逻辑刷新。
- `undoQueueClear` 逻辑：无快照 → `queue_undo_none`；过期 → `undo_expired`；`kind == clear` 且 `len(a.ids) != 0` → `undo_expired`；`kind == remove` 且当前 `a.ids` 不等于 `expected`（逐元素）→ `undo_expired`；否则恢复 `ids` 副本、夹紧光标、刷新过滤、状态同时沿用 `queue_restored`（"Restored %d queued tracks"）。
- `popPlayableQueueID` 与 `playSelectedQueueItem` 仍清除快照。

## 备选方案

- 独立多级撤销：复杂度高且超出当前单步撤销模型，否决。
