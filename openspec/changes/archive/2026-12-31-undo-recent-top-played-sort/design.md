# Design

- 排序快照：`recentSortUndo struct { order []string; cursorID string; expiresAt time.Time }` 与 `topPlayedSortUndo` 同构，分别挂在 `RecentState.recentSortUndo`、`TopPlayedState.tpSortUndo`。`handleRecentSort`/`handleTopPlayedSort` 在重排前记录当前显示条目 ID 序列（`recentTracks` / `tpEntries` 顺序）与光标曲目 ID，并设置 `expiresAt = now + recentUndoWindow`（5 秒，与现有撤销窗口一致）。
- `actionReplayUndo` 处理顺序：若 `a.recentSortUndo != nil` 走排序撤销（校验过期与当前 ID 序列仍等于排序后的序列？——排序后再移除/清空会改变列表：`u` 若先遇到排序快照但列表已变，应判断「当前顺序是否由该排序产生」：快照同时记录 `after []string`（排序后的序列），当前序列等于 `after` 才恢复，否则过期并清空；清空/移除会清空 `recentSortUndo` 槽位以保持「最新操作生效」）；否则走现有 `undoRecentRestore()`。最常播放同理：排序快照与 `undoTopPlay` 互斥槽位（排序清空 `undoTopPlay`，清空统计清空 `tpSortUndo`），`actionTopPlayedUndoClear` 优先检查排序快照。
- 恢复操作：按快照 `order` 重排 `recentTracks`/`recentTimes`（平行切片同步重排）或 `tpEntries`，重置 `recentSort`/`tpSort` 为默认枚举值，重建过滤，光标定位到 `cursorID`（若仍可见），状态栏 `sort_restored` 新键（"Restored sort order" / "已恢复排序顺序"）；`keep*CursorVisible()`。
- 再次排序替换旧排序快照（不叠加）；关闭浮层时清空排序快照（排序状态归默认，快照失效）。

## Verification

- 新增 `internal/tui/recent_top_sort_undo_test.go`：最近播放排序后 `u` 恢复默认顺序与光标；两次排序只撤销最近一次（回到第一次排序后的顺序）；排序后移除/清空使排序快照失效；超时；最常播放排序 `u` 恢复次数降序；`C` 清空统计后 `u` 仍恢复统计（槽位更新）。
- 既有 `recent_undo_test.go`、`top_played_undo_test.go`、`recent_top_played_sort_test.go` 通过。
- 全套门禁。
