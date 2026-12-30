## 1. 实现

- [x] 1.1 `internal/tui/keymap.go`、`i18n.go`: `queue.sort` 动作（`o`）、文案与帮助刷新。
- [x] 1.2 `internal/tui/state.go`: `undoQueueSortOp` 与 `QueueState.queueSortOrder`。
- [x] 1.3 `internal/tui/queue.go`: `actionQueueSort` 处理、排序与快照、`undoQueueClear` 支持排序快照。
- [x] 1.4 `README.md`: 功能表更新。

## 2. 测试与验证

- [x] 2.1 `internal/tui/queue_sort_test.go`。
- [x] 2.2 刷新帮助 golden 与 README 键位表；全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
