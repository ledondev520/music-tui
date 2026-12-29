## Context

`actionQueueOpen` 设置 `a.cursor = 0; a.ovlScrollRow = 0`。`popPlayableQueueID` 弹出队首后没有调整 `cursor`，`clampQueueCursor` 只在 `pop` 的耗尽分支调用；队列缩短后游标可能越界。用户在队列中选中某项、关闭、再打开时，重置为 0 也让选中位置丢失。

## Decisions

- 打开时调用 `a.clampQueueCursor()` 夹紧 `cursor`（空队列自然为 0），然后 `a.keepQueueCursorVisible()` 让 `ovlScrollRow` 对准当前光标；不再无脑把光标重置为 0。
- 保留 `cursor` 的内存值跨越打开/关闭，与队列生命周期一致（队列不持久化）。
