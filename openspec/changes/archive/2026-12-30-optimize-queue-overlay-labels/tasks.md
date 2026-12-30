## 1. 实现

- [x] 1.1 `internal/tui/render_overlays.go`: `renderQueueOverlay` 去掉 `timeLabels` 预分配，可见行用 `writeDuration` 直接写时长列。

## 2. 验证

- [x] 2.1 运行 queue duration/golden/overlay 测试；对比 `BenchmarkRenderQueueOverlay200`。
- [x] 2.2 全套门禁（gofmt、generate、build、vet、test、race、golangci-lint）；CHANGELOG；归档。
