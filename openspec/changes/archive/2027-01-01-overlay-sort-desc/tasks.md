# Tasks

## 1. 实现

- [x] `internal/tui/recent.go` / `top_played.go` / `duplicates.go` / `state.go` / `recent_top_sort.go`：倒序标志、切换函数与撤销快照。
- [x] `internal/tui/keymap.go` / `i18n.go` / `render_overlays.go`：`O` 绑定、动作描述与标题徽标。

## 2. 测试与文档

- [x] 新增 `internal/tui/overlay_sort_desc_test.go`：三个浮层的 `O` 倒序、光标保持、撤销、重复浮层重置与标题徽标、键位作用域。
- [x] 更新 README 生成键位表、golden help 快照、CHANGELOG。
- [x] 门禁：`gofmt -l cmd internal`、`go generate ./...`、`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race $(go list ./... | grep -v internal/audio) -count=1`、`golangci-lint run ./...`、`openspec validate --all --strict`。
