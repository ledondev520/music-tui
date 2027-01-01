# Tasks

## 1. 实现

- [x] `cmd/music-tui/cli_playlist.go`：抽取共用插入逻辑并新增 `runPlaylistInsertSearch`。
- [x] `cmd/music-tui/cli_args.go` / `main.go`：`--playlist-insert-search` 解析、校验、帮助与分派。

## 2. 测试与文档

- [x] `cmd/music-tui/main_playlist_insert_search_test.go` 与 `main_test.go` 旗标列表。
- [x] 更新 README、CHANGELOG。
- [x] 门禁：`gofmt -l cmd internal`、`go generate ./...`、`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race $(go list ./... | grep -v internal/audio) -count=1`、`golangci-lint run ./...`、`openspec validate --all --strict`。
