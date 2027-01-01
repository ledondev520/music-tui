# Tasks

## 1. 实现

- [x] `internal/library/sort.go`：`SortTracksDesc` 与方向感知的比较器。
- [x] `internal/store/settings_keys.go`：`KeySortDesc` 与取值常量。
- [x] `internal/tui/sort_order.go` / `state.go` / `new_app.go` / `update.go`：曲库倒序持久化与恢复。
- [x] `internal/tui/queue.go` / `context_playlist.go`：队列与歌单 `O` 切换。
- [x] `internal/tui/keymap.go` / `i18n.go`：绑定与提示。

## 2. 测试与文档

- [x] `internal/library/sort_order_test.go`：`SortTracksDesc` 各字段方向、缺值置后、并列回退。
- [x] 新增 `internal/tui/sort_desc_test.go`：曲库 `O` 持久化/恢复/光标保持、队列与歌单 `O` + 撤销、键位作用域。
- [x] 更新 README 生成键位表、golden help 快照、CHANGELOG。
- [x] 门禁：`gofmt -l cmd internal`、`go generate ./...`、`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race $(go list ./... | grep -v internal/audio) -count=1`、`golangci-lint run ./...`、`openspec validate --all --strict`。
