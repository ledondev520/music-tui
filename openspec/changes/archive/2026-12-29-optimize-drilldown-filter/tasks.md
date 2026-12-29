## 1. 实现

- [x] `internal/tui/search.go`：新增 `selectDrilldownIndices`。
- [x] `internal/tui/actions_filter.go`：下钻分支改用 `selectDrilldownIndices`，删除 `source` 拷贝与 `idToPos` 映射。
- [x] `internal/tui/perf_bench_test.go`：新增 `BenchmarkApplyFilterDrilldown10K`。
- [x] 新增等价性测试：下钻过滤结果（各查询、格式偏好）与旧重映射实现一致。

## 2. 验证

- [x] `gofmt -l cmd internal` 无输出
- [x] `go vet ./...`、`go test ./...`、`go test -race $(go list ./... | grep -v internal/audio)`
- [x] `go test ./internal/tui -run '^$' -bench 'ApplyFilter' -benchmem` 前后对比
- [x] `openspec validate optimize-drilldown-filter --strict`
