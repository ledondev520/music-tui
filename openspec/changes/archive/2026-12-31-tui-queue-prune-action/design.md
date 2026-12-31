# Design
- `actionQueuePrune ActionID = "queue.prune"`，绑定 `X`（`scopeOverlayQueue`，groupObject，rank 46）；`X` 当前在注册表中未占用（`x` 是 `queue.remove`，`C` 是 `queue.clear`）。
- `queue.go` 的 `handleQueueAction` 新增 `case actionQueuePrune`：使用 `a.trackPos(id) < 0` 判定缺失（与 `--queue-prune` 一致：库内不存在即缺失）；无缺失时直接返回不覆盖既有快照；否则记录 `undoQueueClear{kind: undoQueuePruneOp, ids, cursor, expected: kept}`，替换 `a.ids`，清空 `qQuery/qFiltered`，光标夹紧到 `queueViewLen()-1`（至少 0），`ovlScrollRow=0`，状态 `fmt.Sprintf(T("queue_pruned"), removed)`；`undoQueueClear` 的 expected 校验分支加入 `undoQueuePruneOp`。
- `state.go` 新增 `undoQueuePruneOp`。
- i18n 新增：`hint_prune_missing`（Prune missing / 移除缺失）、`action_queue_prune`（Remove missing queue entries / 移除缺失队列条目）、`queue_pruned`（Removed %d missing tracks from the queue / 已移除 %d 条缺失队列曲目）。
- 改键后运行 `go generate ./...` 回填 README，并用 `-update-golden` 重生成帮助浮层 golden。
