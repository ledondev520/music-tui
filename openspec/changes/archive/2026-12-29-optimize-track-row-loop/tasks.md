## 1. 实现

- [x] `internal/tui/render.go`：新增 `fitWidth` / `fitWidthLeft`，改写 `formatDuration` 为无 fmt 分配实现。
- [x] `internal/tui/render_tracklist_shared.go`：右列宽度与 midAvail 提到循环外，行内改用 `fitWidth`/`fitWidthLeft`。
- [x] `internal/tui/render_tab_groups.go`、`internal/tui/render_tab_playlist.go`：行内改用 `fitWidth`/`fitWidthLeft`。
- [x] 测试：`fitWidth`/`fitWidthLeft` 与旧 `padRight(truncate(...))` 等价（ASCII/CJK/宽字符/窄宽度）；`formatDuration` 边界。

## 2. 验证

- [x] `gofmt -l cmd internal` 无输出
- [x] `go vet ./...`、`go test ./...`、`go test -race $(go list ./... | grep -v internal/audio)`
- [x] `go test ./internal/tui -run '^$' -bench 'ViewNormal10K' -benchmem` 前后对比
- [x] `openspec validate optimize-track-row-loop --strict`
