# Tasks

- [x] 1.1 `internal/tui/recent_top_sort.go`：`applyRecentSort` 默认分支按 `recentTimes` 降序稳定重排并对齐 `recentTimes`；`applyTopPlayedSort` 默认分支按 `PlayCount` 降序、`LastPlayedAt` 降序稳定重排。
- [x] 1.2 `internal/tui/recent_top_played_sort_test.go`：新增循环回默认恢复顺序的断言（最近播放按时间、最常播放按次数/时间），保留全部字段循环测试。
- [x] 2. 全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
