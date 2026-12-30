## 1. 实现

- [x] `internal/tui/render.go`：`strWidth` 快速路径支持 SGR 跳过与已知单宽非 ASCII rune 计数，其余回退 `ansi.StringWidth`。

## 2. 测试

- [x] 穷举放行区段每个 rune 与 `ansi.StringWidth` 一致；新增混合 ANSI/Nerd Font/标点/宽字符/emoji 等价用例与分配测试。
- [x] `go test ./internal/tui -run TestGoldenRender` 快照一致。
- [x] 对比 `BenchmarkViewNormal10K` 前后。

## 3. 验证

- [x] `gofmt -l cmd internal` 无输出
- [x] `go vet ./...`、`go test ./...`、`go test -race $(go list ./... | grep -v internal/audio)`
- [x] `timeout 120 golangci-lint run ./...` 无问题
- [x] `openspec validate optimize-strwidth-unicode --strict`
