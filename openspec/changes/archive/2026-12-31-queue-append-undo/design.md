# Design: 队列入队撤销

## 快照语义

`undoQueueClear` 已有 `kind`、`ids`、`expected`、`cursor`、`expiresAt`；新增 `undoQueueEnqueueOp`。入队前记录 `ids`（入队前队列副本）与真实光标（`queueIndexOf(a.cursor)`，无过滤时即 `a.cursor`）；入队后 `expected` 为入队后的队列副本。`undoQueueClear()` 校验 `equalQueueIDs(a.ids, u.expected)` 通过后恢复 `u.ids` 与光标；恢复消息沿用 `queue_restored`。

## 记录位置

`enqueue(id, front)` 只负责切片修改；在 `enqueueTrackFeedback`（列表/最近/最常播放浮层共用，带重复与成功反馈）中，当入队成功时在调用 `a.enqueue` 之前记录 `snapshotQueueBeforeEnqueue(front)`；若入队失败（重复）不覆盖已有快照。搜索面板入队同样经 `enqueueTrackFeedback` 或对应 action 路径，统一走该函数。

## 与现有撤销的关系

入队成功会替换待撤销快照（最近操作优先，与其它操作一致）；重复入队不改变队列也不改动快照。`queue_undo_none` / `undo_expired` 行为不变。
