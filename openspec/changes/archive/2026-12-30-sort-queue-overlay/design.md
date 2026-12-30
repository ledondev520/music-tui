# Design

- `actionQueueSort ActionID = "queue.sort"`，注册 `b(actionQueueSort, []string{"o"}, "o", "o", "hint_sort", "action_queue_sort", groupObject, 46, allScopes(scopeOverlayQueue))`；i18n `action_queue_sort` = "Sort queue" / "排序队列"；帮助 golden 与 README 键位表刷新。队列浮层中 `o` 不与全局或其它绑定冲突（本地/歌单浮层均为独立作用域）。
- `handleQueueAction` 新增 `case actionQueueSort`：队列条目 `len(a.ids) <= 1` 时无操作且无提示（与 `queue.shuffle` 一致）；否则记录快照 `undoQueueClear{kind: undoQueueSortOp, ids: 复制原队列, cursor: 当前真实索引, expiresAt: now + queueUndoWindow}`；把仍在库中的条目按 `library.SortTracks` 循环顺序 `next := library.NextSortOrder(a.queueSortOrder)` 排序（`a.queueSortOrder` 为队列浮层独立的排序循环状态，新增于 `QueueState`，不持久化，不影响本地曲库 `a.sortOrder`）；缺失条目的索引位置保持不变，其余按排序结果依次写入这些位置；`snap.expected` 记录排序后队列；过滤清除、光标复位 0、`ovlScrollRow = 0`，状态栏 `sort_status` + `sortOrderLabel(next)`。
- `undoQueueClear` 的 `case` 改为 `undoQueueRemoveOp, undoQueueShuffleOp, undoQueueMoveOp, undoQueueSortOp: expired = !equalQueueIDs(a.ids, u.expected)`；恢复路径复用既有逻辑；`queueMoved` 等消费队列路径已会 `undoClear = nil`。
- `queueSortOrder` 状态放在 `QueueState`（`state.go`）中，`SortRecentlyAdded` 依赖 `Track.AddedAt`（360 轮已填充到 `AllTracks`，队列条目的 `findTrackByID` 来自 `a.tracks`，含 `AddedAt`）。
- 规格：`playback-queue` 新增 ADDED「队列按字段排序」需求（循环顺序、缺失条目位置保持、过滤清除与光标复位、状态栏提示、单条/空队列无操作、不影响播放与其他列表）；`keybinding-system` 新增 ADDED「队列排序键位」需求（`overlay.queue` 把 `queue.sort` 绑定到 `o`，其他作用域不解析 `o` 为 `queue.sort`；本地曲库仍为 `library.cycle_sort`，歌单曲目层仍为 `playlist.sort`）。
- README：队列浮层键位表由生成器刷新；功能表「播放队列」补 `o` 排序与撤销。

## Verification

- 新增 `internal/tui/queue_sort_test.go`: 标题排序结果与持久顺序、循环切换、缺失条目保持原位、过滤清除与光标复位、单条/空队列无操作、`u` 撤销排序顺序与光标、排序后队列变化导致过期、连续排序只撤销最近一次、不影响本地 `sortOrder`。
- 全套门禁。
