## 1. 实现

- [x] `internal/tui/render.go`：新增单遍 `measurePanelLines`，`renderPanelBorder` 改用其行宽，移除旧的 `panelBorderFits`/`sgrLeavesStyle` 重复测量。

## 2. 测试

- [x] 现有 `TestRenderPanelBorderFastPathMatchesStyle`、`TestPanelBorderFits`、`TestSGRLeavesStyle` 与新 helper 保持一致（按需调整内部测试）。
- [x] `go test ./internal/tui -run TestGoldenRender` 快照一致。
- [x] 对比 `BenchmarkViewNormal10K` 前后 ns/op。

## 3. 验证

- [x] `gofmt -l cmd internal` 无输出
- [x] `go vet ./...`、`go test ./...`、`go test -race $(go list ./... | grep -v internal/audio)`
- [x] `timeout 120 golangci-lint run ./...` 无问题
- [x] `openspec validate optimize-panel-border-scan --strict`
