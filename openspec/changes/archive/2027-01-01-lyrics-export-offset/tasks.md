# Tasks

## 1. 实现

- [x] `cmd/music-tui/cli_lyrics.go` / `cli_args.go`：偏移读取、时间戳与 `time_ms` 平移、`offset_ms` 字段、帮助更新。

## 2. 测试与文档

- [x] 新增 `cmd/music-tui/main_lyrics_export_offset_test.go`：正/负偏移钳制、文本与 JSON、无偏移兼容。
- [x] 更新 README、CHANGELOG。
- [x] 门禁：`gofmt -l cmd internal`、`go generate ./...`、`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race $(go list ./... | grep -v internal/audio) -count=1`、`golangci-lint run ./...`、`openspec validate --all --strict`。
