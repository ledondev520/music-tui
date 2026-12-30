## 1. 实现

- [x] `internal/tui/render.go`：为 `clipToWidth` 添加单行且宽度已足时的快速路径。

## 2. 测试

- [x] 新增等价性测试：覆盖 ASCII/CJK/ANSI/宽 emoji/超宽/含换行/含制表符/`w<=0` 等输入，比较快速路径与原 `lipgloss.NewStyle().MaxWidth(w).Render(s)` 输出逐字节一致。
- [x] `go test ./internal/tui -run TestGoldenRender` 快照一致。

## 3. 验证

- [x] `gofmt -l cmd internal` 无输出
- [x] `go vet ./...`、`go test ./...`、`go test -race $(go list ./... | grep -v internal/audio)`
- [x] `timeout 120 golangci-lint run ./...` 无问题
- [x] `openspec validate optimize-clip-to-width-fastpath --strict`
