## 1. 实现

- [x] 1.1 `queue.go`: `queueMatches` 使用统一解析/匹配；`applyQueueFilter` / `refreshQueueFilter` 传原始查询。
- [x] 1.2 `recent.go`: `recentMatches` 与 `applyRecentFilter` / `refreshRecentFilter` 同步。

## 2. 测试与文档

- [x] 2.1 在 `queue_search_test.go` 与 `recent_search_test.go` 追加前缀与默认字段用例（`a:`、`s:`、`g:`、`y:`、`f:`、默认专辑匹配、缺失曲目不匹配）。
- [x] 2.2 更新 `library-browsing`、`playback-queue`、`playback-history` 规格；README 搜索行；CHANGELOG；全套门禁与归档。
