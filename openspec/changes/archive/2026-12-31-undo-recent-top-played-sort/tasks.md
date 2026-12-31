## 1. 实现

- [x] 1.1 `internal/tui/state.go`: `recentSortUndo`/`topPlayedSortUndo` 类型与字段。
- [x] 1.2 `internal/tui/recent_top_sort.go`: 排序记录快照；`undoRecentSort`/`undoTopPlayedSort` 恢复与校验。
- [x] 1.3 `internal/tui/recent.go`、`top_played.go`: `u` 动作优先处理排序快照并与移除/清空互斥；`i18n.go` `sort_restored`；关闭清空。

## 2. 测试与验证

- [x] 2.1 `internal/tui/recent_top_sort_undo_test.go`。
- [x] 2.2 全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
