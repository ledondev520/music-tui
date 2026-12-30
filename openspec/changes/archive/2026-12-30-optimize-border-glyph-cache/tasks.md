## 1. 实现

- [x] `internal/tui/render.go`：缓存已着色顶/底边框行（按 profile+innerW），避免重复构造。
- [x] 避免 `strings.Split(content, "\n")` 的切片分配：按索引切片遍历行，补齐空格复用常量块。

## 2. 测试

- [x] 现有 `TestRenderPanelBorder*` / golden 全部通过。
- [x] 对比 `BenchmarkViewNormal10K` 前后。

## 3. 验证

- [x] `gofmt -l cmd internal` 无输出
- [x] `go vet ./...`、`go test ./...`、`go test -race $(go list ./... | grep -v internal/audio)`
- [x] `timeout 120 golangci-lint run ./...` 无问题
- [x] `openspec validate optimize-border-glyph-cache --strict`
