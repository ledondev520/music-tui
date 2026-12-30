## 1. 实现

- [x] 1.1 `internal/tui/i18n.go`: 新增 `queue_total_duration` 中英文案。
- [x] 1.2 `internal/tui/render_overlays.go`: `renderQueueOverlay` 增加每行右侧时长列与标题行总时长（含窄宽度丢弃与 Ascii/TrueColor 分支）。

## 2. 测试与文档

- [x] 2.1 新增 `internal/tui/queue_duration_test.go`（行时长列、缺失/零时长跳过、窄宽度丢弃、标题总时长、过滤 chip 组合、Ascii 纯文本）；刷新 golden。
- [x] 2.2 README、CHANGELOG；全套门禁（gofmt、generate、build、vet、test、race、golangci-lint）；规格校验与归档。
