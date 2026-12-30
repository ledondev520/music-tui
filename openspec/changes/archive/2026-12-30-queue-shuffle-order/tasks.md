## 1. 实现

- [x] 1.1 `internal/tui/keymap.go`、`i18n.go`: `queue.shuffle`（`S`）绑定与本地化文案 `queue_shuffled`。
- [x] 1.2 `internal/tui/state.go`、`queue.go`: `undoQueueShuffleOp` 快照类型、`actionQueueShuffle` 与 `undoQueueClear` 分支。

## 2. 测试

- [x] 2.1 `internal/tui/queue_shuffle_test.go`: 打乱/撤销/超时/过滤/空/键位用例。

## 3. 验证

- [x] 3.1 刷新 README 与 goldens；全套门禁。
- [x] 3.2 CHANGELOG；归档；`openspec validate --all --strict`。
