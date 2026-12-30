## 1. 实现

- [x] 1.1 `internal/tui/state.go`: 增加 `undoQueueMoveOp`。
- [x] 1.2 `internal/tui/queue.go`: 移动操作记录快照；`undoQueueClear` 支持移动快照校验与恢复。

## 2. 测试与验证

- [x] 2.1 `internal/tui/queue_move_undo_test.go`。
- [x] 2.2 全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
