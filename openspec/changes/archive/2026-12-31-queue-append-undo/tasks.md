# Tasks

## 1. 实现

- [x] 1.1 `internal/tui/state.go`：`undoQueueEnqueueOp`。
- [x] 1.2 `internal/tui/queue.go`：入队成功时记录快照；`undoQueueClear` 支持该类型；确认所有入队路径（列表 `e`/`E`、最近/最常播放浮层 `e`/`E`、搜索 `--search-queue` 对应 TUI 路径）经过统一记录点。
- [x] 1.3 相关文档/键位描述核对（`u` 描述与 README 生成表已覆盖，如有变化重生成）。

## 2. 测试与验证

- [x] 2.1 `internal/tui` 新用例：入队后 `u` 恢复顺序与光标、重复入队不改快照、入队后又改动队列则过期、超时过期。
- [x] 2.2 全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
