## 1. 实现

- [x] `internal/tui/render.go`：新增 `centerBlock(content, w, h)`。
- [x] 替换 `lipgloss.Place(..., Center, Center, ...)` 调用点（mini player、mini lyrics、full player、group empty、cover placeholder、centerEmptyLines）。

## 2. 测试

- [x] 新增等价性测试，对多种输入比较 `centerBlock` 与 `lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, content)` 逐字节一致。
- [x] `go test ./internal/tui -run TestGoldenRender` 快照一致。

## 3. 验证

- [x] `gofmt -l cmd internal` 无输出
- [x] `go vet ./...`、`go test ./...`、`go test -race $(go list ./... | grep -v internal/audio)`
- [x] `timeout 120 golangci-lint run ./...` 无问题
- [x] `openspec validate optimize-place-center --strict`
