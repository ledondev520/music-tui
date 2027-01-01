# 队列撤销入队与收听统计最常播放收藏标记

## Why

队列已有丰富的撤销机制（清空、移除、移动、重排、排序、去重、反转、移除缺失均可 `u` 撤销 5 秒），但最常用的入队操作却不可撤销：误按 `e` 或 `E` 把曲目加入队列后只能手动逐条移除。收听统计浮层的 Top tracks 已显示收藏心形标记，但同层的常听艺术家与常听专辑区块行还没有收藏标记，与其他浮层的曲目行视觉不一致。

## What Changes

- 队列撤销扩展到入队：`e`（`queue.append`）、`E`（`queue.insert_next`）及浮层/分组整批入队后 5 秒内按 `u`（`queue.undo_clear`）可撤销该次入队，移除本次新增的队列条目并恢复入队前光标；已有撤销语义（只撤销最近一次、过期提示、被后续操作覆盖失效）不变。
- 收听统计浮层 Top artists 与 Top albums 区块行在收藏集合已加载时显示 2 列收藏标记（该艺术家/专辑歌曲中任一为收藏则显示实心心形，否则留空；计入行宽与右对齐播放次数），与 Top tracks 行对齐；收藏集合未加载时不显示该列；`L` 切换收藏后立即刷新。

## Capabilities

- `playback-queue`：入队撤销。
- `playback-history`：收听统计艺术家/专辑区块收藏标记。
- `keybinding-system` / `library-browsing`：撤销键位说明与收藏标记展示规则补充。

## Impact

- 代码：`internal/tui/queue.go`（`enqueueTrackFeedback`、整批入队调用点）、`internal/tui/render_listening_stats.go`、`internal/tui/listening_stats.go`、`internal/tui/state.go`（`undoQueueEnqueueOp` 已存在）。
- 文档：`README.md`、`CHANGELOG.md`。
- 不受影响：队列持久化格式、CLI 队列模式、收听统计聚合数据与 JSON、其他浮层。

## Non-Goals

- 不新增撤销键位；不改动队列 `u` 撤销窗口；不改变收听统计排行算法。
