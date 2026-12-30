## 1. 实现

- [x] `internal/tui/render.go`：新增 `renderOverlayBox(rows, innerW)` 快速路径（含回退）。
- [x] `internal/tui/render_overlays.go`：`renderScrollableOverlayLazy` 使用 `renderOverlayBox` 与 `centerBlock`。

## 2. 测试

- [x] 新增等价性测试比较 `renderOverlayBox` 与 `styleOverlayBox.Render(joinVerticalLeft(rows...))` 逐字节一致（含短行/空行/ANSI/CJK/多色彩档位）。
- [x] `TestGoldenRender` 快照一致；对比 `BenchmarkRenderQueueOverlay200` 与 `BenchmarkRenderAddToPlaylistOverlay` 前后。

## 3. 验证

- [x] `gofmt -l cmd internal` 无输出
- [x] `go vet ./...`、`go test ./...`、`go test -race $(go list ./... | grep -v internal/audio)`
- [x] `timeout 120 golangci-lint run ./...` 无问题
- [x] `openspec validate optimize-overlay-box-render --strict`
