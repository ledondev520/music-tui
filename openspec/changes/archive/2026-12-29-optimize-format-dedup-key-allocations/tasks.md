## 1. 优化 formatDedupKey

- [x] 1.1 `actions_filter.go` 重写 `formatDedupKey` 为单缓冲写入 + ASCII 快路径小写折叠。
- [x] 1.2 验证：`gofmt -l cmd internal`、`go build ./...`、`go vet ./...`、`go test ./...`。

## 2. 测试与基准

- [x] 2.1 新增等价性测试覆盖空字段/Unicode/ASCII 混合。
- [x] 2.2 运行 `go test -race $(go list ./... | grep -v internal/audio)`、`timeout 120 golangci-lint run ./...`、基准前后对比。
