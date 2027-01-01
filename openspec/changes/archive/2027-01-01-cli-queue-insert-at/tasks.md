# Tasks

## 1. 实现

- [x] `cmd/music-tui/cli_args.go`：`--queue-insert` 解析、`--to-index` 组合校验、帮助、模式计数与冲突。
- [x] `cmd/music-tui/cli_queue.go` / `main.go`：`runQueueInsertAt` 与分派。

## 2. 测试与文档

- [x] `cmd/music-tui/main_queue_insert_test.go` 与 `main_test.go` 旗标列表。
- [x] 更新 README、CHANGELOG。
- [x] 门禁：`gofmt -l cmd internal`、`go generate ./...`、`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race $(go list ./... | grep -v internal/audio) -count=1`、`golangci-lint run ./...`、`openspec validate --all --strict`。
