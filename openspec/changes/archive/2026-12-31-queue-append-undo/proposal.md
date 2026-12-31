# Proposal: 队列入队撤销

## Why

队列浮层中清空、移除、移动、随机重排与排序都可在 5 秒内用 `u` 撤销，但误按 `e`/`E` 或 `--queue` / `--search-queue` 等入队操作只能手动移除。与队列其他破坏性/改写操作保持一致，入队也应可撤销（最近一次入队可直接恢复入队前的队列与光标）。

## What Changes

- 入队（`queue.append` / `queue.insert_next` 从任意列表、最近/最常播放浮层、搜索面板触发）成功后记录撤销快照（入队前的队列 ID 与真实光标）；5 秒内 `u`（`queue.undo_clear`）恢复入队前顺序与光标并显示本地化恢复提示；若入队后队列又被其他操作改动、队列被消费/播放或超时则提示撤销已过期。
- 重复入队（曲目已在队列中）不改变撤销快照。

## Capabilities

- `playback-queue`: 队列面板撤销范围包含入队。

## Impact

- 受影响代码：`internal/tui/queue.go`（`enqueue` 调用方记录快照，`undoQueueClear` 复用现有 `undoQueueRemoveOp`/通用校验机制或新增 `undoQueueEnqueueOp` 校验）、`internal/tui/keymap.go` 与 README 生成键位说明（`u` 描述已覆盖）、`internal/tui/state.go`。
- 不改变队列持久化格式。

## Non-Goals

- 不撤销队列消费（自然播完/切歌移除队首）。
- 不把 `--queue` 等一次性 CLI 入队纳入 TUI 撤销。
