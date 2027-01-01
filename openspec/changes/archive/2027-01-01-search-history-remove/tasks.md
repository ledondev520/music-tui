# Tasks

## 1. 实现

- [x] `cmd/music-tui/cli_args.go` / `cli_lyrics.go` / `main.go`：`--remove-search-history` 旗标、校验、帮助、`runRemoveSearchHistory` 与分派。
- [x] `internal/tui/keymap.go` / `keys_search.go` / `i18n.go`：`Ctrl+X` 删除选中历史动作与状态提示。

## 2. 测试与文档

- [x] 新增 `cmd/music-tui/main_search_history_remove_test.go`：解析接受/拒绝、精确匹配、去重、dry-run、未命中、空/非法设置、全删。
- [x] 扩展 `internal/tui/search_history_test.go`：键位解析与作用域、删除游标前移/回草稿、持久化、no-op。
- [x] 更新 README 键位表生成、golden 帮助快照、CHANGELOG。
- [x] 门禁：`gofmt -l cmd internal`、`go generate ./...`、`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race $(go list ./... | grep -v internal/audio) -count=1`、`golangci-lint run ./...`、`openspec validate --all --strict`。
