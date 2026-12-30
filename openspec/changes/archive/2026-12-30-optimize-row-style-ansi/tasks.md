## 1. 实现

- [x] 曲目、歌单、分组与浮层行样式改用 `ansiStyled`，与 lipgloss 输出逐字节一致。
- [x] `styleModeIcon` 渲染替换为 `ansiStyled` 并移除不再使用的样式变量。

## 2. 测试

- [x] 新增等价性测试（行样式 × TrueColor/ANSI256/ANSI/Ascii）。
- [x] `go test ./internal/tui -run TestGoldenRender` 快照一致。
- [x] 对比 `BenchmarkViewNormal10K` 前后。

## 3. 验证

- [x] `gofmt -l cmd internal` 无输出
- [x] `go vet ./...`、`go test ./...`、`go test -race $(go list ./... | grep -v internal/audio)`
- [x] `timeout 120 golangci-lint run ./...` 无问题
- [x] `openspec validate optimize-row-style-ansi --strict`
