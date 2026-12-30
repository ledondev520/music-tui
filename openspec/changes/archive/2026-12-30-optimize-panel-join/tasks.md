## 1. 实现

- [x] `internal/tui/render.go`：新增 `joinHorizontalTop`、`joinVerticalLeft`、`joinVerticalCenter`。
- [x] 替换 `lipgloss.JoinHorizontal`/`JoinVertical` 调用点。

## 2. 测试

- [x] 新增等价性测试，比较与 lipgloss 输出逐字节一致。
- [x] `go test ./internal/tui -run TestGoldenRender` 快照一致。
- [x] 对比 `BenchmarkViewNormal10K` 前后。

## 3. 验证

- [x] `gofmt -l cmd internal` 无输出
- [x] `go vet ./...`、`go test ./...`、`go test -race $(go list ./... | grep -v internal/audio)`
- [x] `timeout 120 golangci-lint run ./...` 无问题
- [x] `openspec validate optimize-panel-join --strict`
