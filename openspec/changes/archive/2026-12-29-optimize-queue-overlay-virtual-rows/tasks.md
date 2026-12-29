## 1. 实现按需行渲染

- [x] 1.1 在 `internal/tui/render_overlays.go` 抽取滚动窗口计算与懒渲染入口 `renderScrollableOverlayLazy`，保持 `renderScrollableOverlay` 输出不变。
- [x] 1.2 队列浮层改用按需行渲染，仅构建可见窗口内的行，并用 `trackPos` 直接定位曲目避免拷贝。
- [x] 1.3 验证：`gofmt -l cmd internal`、`go build ./...`、`go vet ./...`、`go test ./...`。

## 2. 测试与基准

- [x] 2.1 新增测试：队列浮层在滚动前后仅渲染可见行、内容与预期一致、空队列与缺失曲目占位不变。
- [x] 2.2 运行 `go test -race $(go list ./... | grep -v internal/audio)`、`timeout 120 golangci-lint run ./...`、`BenchmarkRenderQueueOverlay200 -benchmem` 并记录对比。
