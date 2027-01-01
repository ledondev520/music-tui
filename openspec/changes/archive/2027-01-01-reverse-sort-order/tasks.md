# Tasks

## 1. 实现

- [x] `cmd/music-tui/cli_args.go`：`--sort-desc` 旗标、校验、帮助、传入 `cliArgs.sortDesc`。
- [x] `cmd/music-tui/cli_library.go` / `cli_playlist.go` / `cli_queue.go` / `cli_stats.go` / `cli_data.go` / `cli_lyrics.go` / `cli_history.go`：全部 `--sort-by` 路径在结尾按 `sortDesc` 反转。

## 2. 测试与文档

- [x] 新增 `cmd/music-tui/main_sort_desc_test.go`：各模式正序/倒序、缺少 --sort-by 拒绝、帮助。
- [x] 更新 `main_test.go` 旗标清单、README、CHANGELOG。
- [x] 门禁：`gofmt -l cmd internal`、`go generate ./...`、`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race $(go list ./... | grep -v internal/audio) -count=1`、`golangci-lint run ./...`、`openspec validate --all --strict`。
