## 1. 实现

- [x] `internal/tui/render.go`：新增 `ansiStyled` 辅助函数，移除不再使用的状态栏/标签栏样式。
- [x] `render_tab_tracklist.go`/`render_statusbar.go` 使用该函数替换 `Style.Render` 调用。

## 2. 测试

- [x] 新增等价性测试覆盖前景/背景/粗体组合与不同色彩档位，与 lipgloss 输出逐字节一致。
- [x] `go test ./internal/tui -run TestGoldenRender` 快照一致。
- [x] 对比 `BenchmarkViewNormal10K` 前后。

## 3. 验证

- [x] `gofmt -l cmd internal` 无输出
- [x] `go vet ./...`、`go test ./...`、`go test -race $(go list ./... | grep -v internal/audio)`
- [x] `timeout 120 golangci-lint run ./...` 无问题
- [x] `openspec validate optimize-render-status-tab --strict`
