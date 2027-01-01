# Tasks

## 1. 实现

- [x] `internal/store/settings_keys.go`：`KeyFavoritesOnly` 与取值常量。
- [x] `internal/tui/state.go` / `new_app.go`：`favoritesOnly` 字段与持久化恢复。
- [x] `internal/tui/actions_filter.go` / `groups.go` / `keys_tracklist_shared.go` / `playlist_search.go` / `update.go`：过滤、分组重算、Esc 清除、收藏变更重算。
- [x] `internal/tui/keymap.go` / `i18n.go` / `render_tracklist_shared.go` / `render_tab_groups.go`：`F` 绑定、动作处理、标题小标签与状态提示。

## 2. 测试与文档

- [x] 新增 `internal/tui/favorites_only_test.go`：切换/持久化/恢复、分组与下钻过滤、Esc 清除、收藏变更重算、歌单作用域不可解析、标题标签。
- [x] 更新 README（功能表 + 生成键位表）、CHANGELOG、golden help 快照。
- [x] 门禁：`gofmt -l cmd internal`、`go generate ./...`、`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race $(go list ./... | grep -v internal/audio) -count=1`、`golangci-lint run ./...`、`openspec validate --all --strict`。
