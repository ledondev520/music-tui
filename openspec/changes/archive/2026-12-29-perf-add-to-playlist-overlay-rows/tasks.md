## 1. 接入按需行渲染

- [x] 1.1 `render_overlays.go` 的 `renderAddToPlaylistOverlay` 歌单选择列表改用 `renderScrollableOverlayLazy`。
- [x] 1.2 验证：`gofmt -l cmd internal`、`go build ./...`、`go vet ./...`、`go test ./...`。

## 2. 测试与基准

- [x] 2.1 新增测试：歌单选择浮层在长列表滚动前后只渲染可见行且内容正确；空列表空态不变。
- [x] 2.2 新增 `BenchmarkRenderAddToPlaylistOverlay`，运行 `go test -race $(go list ./... | grep -v internal/audio)`、`timeout 120 golangci-lint run ./...` 并记录前后对比。
