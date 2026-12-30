## 1. 实现

- [x] `internal/tui/render.go`：新增 `centerLines` 辅助函数。
- [x] 替换 mini player、full player、mini lyrics 中单行居中样式渲染，移除不再使用的居中样式。

## 2. 测试

- [x] 新增等价性测试与 lipgloss 原样式逐字节对比。
- [x] `go test ./internal/tui -run TestGoldenRender` 快照一致。
- [x] 对比 `BenchmarkViewNormal10K` 前后。

## 3. 验证

- [x] `gofmt -l cmd internal` 无输出
- [x] `go vet ./...`、`go test ./...`、`go test -race $(go list ./... | grep -v internal/audio)`
- [x] `timeout 120 golangci-lint run ./...` 无问题
- [x] `openspec validate optimize-centered-styles --strict`
