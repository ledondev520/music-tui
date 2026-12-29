## 1. 预计算排序键

- [x] 1.1 `internal/library/sort.go` 实现 `sortKey`/`makeSortKey`，`SortByArtistAlbum` 预计算键后按索引稳定排序并回写。
- [x] 1.2 验证：`gofmt -l cmd internal`、`go build ./...`、`go vet ./...`、`go test ./...`。

## 2. 测试与基准

- [x] 2.1 新增 `BenchmarkSortByArtistAlbum10K` 并在测试中加入旧比较逻辑等价性测试。
- [x] 2.2 运行 `go test -race $(go list ./... | grep -v internal/audio)`、`timeout 120 golangci-lint run ./...`，记录基准前后对比。
