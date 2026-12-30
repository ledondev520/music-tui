# Proposal: undo-queue-move

## Why

队列面板的 `J`/`K` 移动选中项会立即改写队列顺序，但没有撤销手段；同面板的清空、移除与随机重排都可在 5 秒内用 `u`（`queue.undo_clear`）恢复。移动是队列里最常用的整理操作，误触后应能一键撤销，与其他队列操作保持一致的撤销模型。

## What Changes

- 队列 `u`（`queue.undo_clear`，5 秒窗口）扩展：除清空、移除、随机重排外，还可把最近一次 `J`/`K` 移动撤回到移动前的完整队列顺序与光标位置；所有队列操作共用同一最新生效槽位，新的操作覆盖旧快照。
- 移动后队列若又被其他操作改变（再次移动、入队、移除、清空、随机重排或播放消费），`u` 不再恢复并提示撤销已过期；超时或无记录时同样提示。
- 规格：`playback-queue` 的「队列面板」需求把「清空、移除或随机重排」扩展为包含移动，并补对应场景；`keybinding-system` 队列撤销键位描述保持绑定不变。

## Capabilities

- `playback-queue`

## Impact

- `internal/tui/queue.go`、`state.go`；新增 `queue_move_undo_test.go`。
