# Tasks

## 1. 实现

- [x] `internal/store/playlist.go`：`InsertTrackAtPosition`。
- [x] `cmd/music-tui/cli_args.go`、`cli_playlist.go`、`main.go`：`--playlist-insert` 模式与 `--to-position` 扩展。

## 2. 测试与文档

- [x] `internal/store/playlist_test.go` 与 `cmd/music-tui/main_playlist_insert_test.go`；`main_test.go` 旗标列表。
- [x] 更新 README、CHANGELOG。
- [x] 门禁：`gofmt -l cmd internal`、`go generate ./...`、`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race $(go list ./... | grep -v internal/audio) -count=1`、`golangci-lint run ./...`、`openspec validate --all --strict`。
