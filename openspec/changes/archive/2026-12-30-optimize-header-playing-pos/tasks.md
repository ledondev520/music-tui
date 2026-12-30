## 1. 实现

- [x] `internal/tui/render_tracklist_shared.go`：头部只调用一次 `PlayingPos`。

## 2. 验证

- [x] `gofmt -l cmd internal` 无输出
- [x] `go vet ./...`、`go test ./...`、`go test -race $(go list ./... | grep -v internal/audio)`
- [x] `openspec validate optimize-header-playing-pos --strict`
