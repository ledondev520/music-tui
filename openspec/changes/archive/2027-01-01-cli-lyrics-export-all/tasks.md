# Tasks

## 1. 实现

- [x] `cmd/music-tui/cli_args.go`：`--export-all-lyrics` 解析、校验、帮助、allow lists、模式计数。
- [x] `cmd/music-tui/cli_lyrics.go`：`runExportAllLyrics` 与辅助函数；`main.go` 分派。

## 2. 测试与文档

- [x] `cmd/music-tui/main_lyrics_export_all_test.go`；`main_test.go` 旗标列表。
- [x] 更新 README、CHANGELOG。
- [x] 门禁：`gofmt -l cmd internal`、`go generate ./...`、`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race $(go list ./... | grep -v internal/audio) -count=1`、`golangci-lint run ./...`、`openspec validate --all --strict`。
