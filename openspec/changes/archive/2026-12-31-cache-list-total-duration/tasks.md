## 1. 实现

- [x] 1.1 `internal/tui/state.go`、`actions_filter.go`、`context_local.go`: 本地显示列表总时长缓存与失效。
- [x] 1.2 `internal/tui/state.go`、`playlist_search.go`、`update.go`、`context_playlist.go`（及 `plTracks` 赋值处）: 歌单曲目总时长缓存与刷新。
- [x] 1.3 基准 `BenchmarkViewNormal10K` 前后对比记录到 design。

## 2. 测试与验证

- [x] 2.1 `internal/tui/list_total_duration_cache_test.go`。
- [x] 2.2 全套门禁；golden 不变；CHANGELOG；归档；`openspec validate --all --strict`。
