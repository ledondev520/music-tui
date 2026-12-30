# Design

- 新增 `ActionID = "queue.shuffle"`，仅 `overlay.queue` 作用域绑定 `S`（歌单曲目层的 `S` 仍是 `playlist.shuffle`，作用域隔离）。
- `actionQueueShuffle`：`len(a.ids) <= 1` 无操作；记录 `undoQueueClear{kind: undoQueueShuffleOp, ids: 打乱前拷贝, cursor: 真实光标, expected: 打乱后队列}`，随后对 `a.ids` 原地 Fisher-Yates 打乱（使用 `queueShuffleRand` 包级变量，测试可替换为确定性序列）；清除过滤与输入，光标复位 0，状态栏 `queue_shuffled`（"Shuffled %d queued tracks"/"已随机重排 %d 首队列曲目"）。
- `undoQueueClear` 增加 `undoQueueShuffleOp` 分支：与 remove 相同使用 `equalQueueIDs(a.ids, u.expected)` 校验；恢复 ids 拷贝、过滤器重建、光标映射与提示复用 `queue_restored`。
- 与现有 `undoClear` 语义一致：`queue.undo_clear` 最近一次快照生效（clear/remove/shuffle 相互覆盖）；`popPlayableQueueID` 与 `playSelectedQueueItem` 消费队列时清空快照。

## 验证

- `internal/tui/queue_shuffle_test.go`: 打乱集合不变、确定随机源下顺序、撤销恢复顺序与光标、超时/改动失效、空与单项无操作、过滤清除、键位与 README。
- 刷新 README 键位表与 help goldens；全套门禁。
