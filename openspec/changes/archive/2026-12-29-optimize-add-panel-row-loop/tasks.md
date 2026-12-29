## 1. 实现

- [x] `internal/tui/render_tab_playlist.go`：`renderAddTrackResults` 列宽计算移出循环。
- [x] 验证既有 `renderAddTrackResults` 测试与基准通过。

## 2. 验证

- [x] `gofmt -l cmd internal` 无输出
- [x] `go vet ./...`、`go test ./...`、`go test -race $(go list ./... | grep -v internal/audio)`
- [x] `openspec validate optimize-add-panel-row-loop --strict`
