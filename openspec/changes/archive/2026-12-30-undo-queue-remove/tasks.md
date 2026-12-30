## 1. 实现

- [x] 1.1 `internal/tui/state.go` / `internal/tui/queue.go`: 快照类型与 `expected`；`queue.remove` 记录快照；`undoQueueClear` 支持两种快照校验与恢复。
- [x] 1.2 规格/文案按需调整（复用既有提示）。

## 2. 测试与文档

- [x] 2.1 新增 `internal/tui/queue_undo_remove_test.go`（移除后撤销原位与光标、超时、队列被改动后过期、清空快照语义不变、无快照提示）。
- [x] 2.2 README 队列行、CHANGELOG、golden；全套门禁；规格校验与归档。
