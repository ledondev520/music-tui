## 1. 实现

- [x] `fitWidth`/`fitWidthLeft` 单次 Builder 拼接。
- [x] `rowMidText`、`trackRightColText` Builder 化。
- [x] `clipToTerminal` 无超宽时跳过切分。

## 2. 测试

- [x] 现有等价性测试与 golden 全部通过。
- [x] 对比 `BenchmarkViewNormal10K` 前后 allocs/op。

## 3. 验证

- [x] `gofmt -l cmd internal` 无输出
- [x] `go vet ./...`、`go test ./...`、`go test -race $(go list ./... | grep -v internal/audio)`
- [x] `timeout 120 golangci-lint run ./...` 无问题
- [x] `openspec validate optimize-view-allocations --strict`
