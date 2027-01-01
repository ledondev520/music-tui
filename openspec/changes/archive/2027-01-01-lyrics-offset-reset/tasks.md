# Tasks

## 1. 实现

- [x] `internal/tui/keymap.go`、`keys.go`、`lyrics_offset.go`、`i18n.go`：`Z` 重置当前曲目歌词偏移。

## 2. 测试与文档

- [x] `internal/tui/lyrics_offset_reset_test.go`；刷新 golden help 与 README 生成表。
- [x] 更新 README、CHANGELOG。
- [x] 门禁：`gofmt -l cmd internal`、`go generate ./...`、`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race $(go list ./... | grep -v internal/audio) -count=1`、`golangci-lint run ./...`、`openspec validate --all --strict`。
