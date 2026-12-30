## 1. 实现

- [x] 1.1 `internal/tui/render.go`: 新增 `overlayBoxRow` 与 `renderOverlayBoxRows`，`renderOverlayBoxSized` 复用。
- [x] 1.2 `internal/tui/render_overlays.go`: `renderScrollableOverlayLazy` 使用 `clipRowMeasured` 携带宽度并改用栈缓冲行切片。
- [x] 1.3 `internal/tui/render_overlays.go`: `settingsRowLine` 增加 Ascii 快路径；`renderSettingsOverlay` 的 `fieldLabel`/`buildFieldLine` 单 builder 构造。

## 2. 验证

- [x] 2.1 新增 `internal/tui/overlay_box_rows_test.go`；设置与 golden 测试通过；对比 `BenchmarkRenderSettingsOverlay`。
- [x] 2.2 全套门禁（gofmt、generate、build、vet、test、race、golangci-lint）；CHANGELOG；归档。
