# Tasks

## 1. 实现

- [x] 1.1 `internal/tui/search.go` 新增 `containsFold` 并用它重写 `trackMatchesQuery`
- [x] 1.2 新增 `internal/tui/search_test.go` 等价测试（各前缀、大小写、中文、空查询）
- [x] 1.3 基准对比 `BenchmarkSelectTrackIndices10K` 前后 allocs

## 2. 验证

- [x] 2.1 `gofmt / go vet / go test ./... / go test -race`
- [x] 2.2 `openspec validate optimize-search-allocations --strict`
