## 1. 实现

- [x] 1.1 `internal/tui/filter_index.go`: `rebuildFilteredPos` 恒等快路径与 map 复用，`filteredPos` 适配。
- [x] 1.2 `internal/tui/search.go`: `containsFoldPre` ASCII `IndexByte` 双首字节快路径。

## 2. 测试与验证

- [x] 2.1 `internal/tui/filter_index_fast_test.go`: 搜索等价性与过滤位置映射用例；更新 `TestFilteredPosUsesCache`。
- [x] 2.2 基准对比与全套门禁（gofmt、generate、build、vet、test、race、golangci-lint）；CHANGELOG；归档。
