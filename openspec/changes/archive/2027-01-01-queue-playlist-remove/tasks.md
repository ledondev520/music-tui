# Tasks

## 1. 实现

- [x] `cmd/music-tui/cli_args.go` / `cli_queue.go` / `main.go`：`--queue-remove-playlist` 旗标、校验、帮助与共享移除函数。

## 2. 测试与文档

- [x] 新增 `cmd/music-tui/main_queue_remove_playlist_test.go`：解析接受/拒绝、按歌单移除、与 `--queue-remove` 组合、dry-run、未知歌单、未命中、重复旗标。
- [x] 更新 `main_test.go` 旗标清单、README、CHANGELOG。
- [x] 门禁：`gofmt -l cmd internal`、`go generate ./...`、`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race $(go list ./... | grep -v internal/audio) -count=1`、`golangci-lint run ./...`、`openspec validate --all --strict`。
