# Tasks

## 1. 实现

- [x] 1.1 `internal/tui/render_overlays.go`：队列浮层帧内 `trackPos` 结果表。
- [x] 1.2 如测量仍重复，优化 `renderOverlayBoxRows`/`clipRowMeasured` 复用。

## 2. 测试与验证

- [x] 2.1 基准前后对比；必要时新增断言测试。
- [x] 2.2 全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
