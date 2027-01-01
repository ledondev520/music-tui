# Tasks

## 1. 实现

- [x] `cmd/music-tui/cli_common.go`：`validSearchHistorySortBy`。
- [x] `cmd/music-tui/cli_lyrics.go`：`filterSearchHistory`、`runListSearchHistory`、`runListSearchHistoryJSON`。
- [x] `cmd/music-tui/cli_args.go` / `main.go`：旗标、校验允许列表、帮助与分派。

## 2. 测试与文档

- [x] 新增 `cmd/music-tui/main_search_history_list_test.go`：解析接受/拒绝、文本/JSON 输出、query/sort/limit、空与非法设置；更新 `main_test.go` 旗标清单。
- [x] 更新 specs、`README.md`、`CHANGELOG.md`。
- [x] 门禁：`gofmt -l cmd internal`、`go generate ./...`、`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race $(go list ./... | grep -v internal/audio) -count=1`、`golangci-lint run ./...`、`openspec validate --all --strict`。
