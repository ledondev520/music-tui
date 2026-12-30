## 1. 搜索解析

- [x] 1.1 `internal/tui/search.go`: 新增词项解析与多词 AND 匹配，接入 `matchTrackQuery`、`selectTrackIndices`、`selectDrilldownIndices`。
- [x] 1.2 `internal/tui/playlist_list_search.go`: 歌单显示名称多词（含引号短语）匹配。

## 2. 测试与文档

- [x] 2.1 `internal/tui/search_test.go`、`playlist_list_search_test.go` 追加多词 AND、跨字段前缀、引号短语、空词项与浮层一致性用例。
- [x] 2.2 README 搜索行、CHANGELOG；全套门禁（gofmt、generate、build、vet、test、race、golangci-lint）；规格校验与归档。
