## 1. 实现

- [x] `internal/tui/render.go`：新增 `renderPanelBorder(content, innerW, innerH)` 快速路径与回退。
- [x] 替换所有 `stylePanelBorder.Width(...).Height(...).Render(...)` 调用点。

## 2. 测试

- [x] 新增等价性测试：对空内容、短行、恰好宽度、多行、行数不足/超出 `innerH`、带 ANSI 样式、CJK/emoji（宽度不足与超宽）、含制表符/回车/换行、`innerW<=0`/`innerH<=0` 等输入，比较 `renderPanelBorder` 与原 `stylePanelBorder.Width(innerW).Height(innerH).Render(content)` 输出逐字节一致。
- [x] `go test ./internal/tui -run TestGoldenRender` 快照一致。
- [x] 对比 `BenchmarkViewNormal10K` 前后 ns/op 与 allocs/op。

## 3. 验证

- [x] `gofmt -l cmd internal` 无输出
- [x] `go vet ./...`、`go test ./...`、`go test -race $(go list ./... | grep -v internal/audio)`
- [x] `timeout 120 golangci-lint run ./...` 无问题
- [x] `openspec validate optimize-panel-border-render --strict`
