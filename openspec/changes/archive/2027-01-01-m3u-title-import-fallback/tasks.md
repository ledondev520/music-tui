# Tasks

## 1. 实现

- [x] `internal/library/m3u.go`：`file://` 解码、`ParseM3UReaderWithTitles` / `ParseM3UWithTitles`、`MatchTrackPathsByTitle`。
- [x] `cmd/music-tui/cli_playlist.go`、`cli_queue.go` 与 `internal/tui/actions_playlist.go`：路径为空时按 `#EXTINF` 标题回退匹配。

## 2. 测试与文档

- [x] `internal/library/m3u_test.go` 与 `cmd/music-tui/main_import_extinf_test.go` 用例。
- [x] 更新 README、CHANGELOG。
- [x] 门禁：`gofmt -l cmd internal`、`go generate ./...`、`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race $(go list ./... | grep -v internal/audio) -count=1`、`golangci-lint run ./...`、`openspec validate --all --strict`。
