## 1. 实现

- [x] `internal/tui/render_overlays.go`：`clipRow` 增加不超宽单行快路径。
- [x] 新增测试：对 ASCII/中文/ANSI/超宽/含换行或制表符的字符串，快路径结果与 `lipgloss.NewStyle().MaxWidth(w).Render` 一致。

## 2. 验证

- [x] `gofmt -l cmd internal` 无输出
- [x] `go vet ./...`、`go test ./...`、`go test -race $(go list ./... | grep -v internal/audio)`
- [x] `go test ./internal/tui -run '^$' -bench 'RenderQueueOverlay200|RenderAddToPlaylistOverlay' -benchmem` 前后对比
- [x] `openspec validate optimize-overlay-row-clip --strict`
