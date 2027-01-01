# Tasks

## 1. 实现

- [x] `internal/store/playlist.go`：`TrimPlaylistFrom`。
- [x] `internal/tui/keymap.go`、`state.go`、`context_playlist.go`、`actions_playlist.go`、`i18n.go`：`X` 截断动作与 `undoKindTrim` 撤销。

## 2. 测试与文档

- [x] `internal/tui/playlist_remove_below_test.go`；刷新 golden help 与 README 生成表。
- [x] 更新 README 功能表、CHANGELOG。
- [x] 门禁：`gofmt -l cmd internal`、`go generate ./...`、`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race $(go list ./... | grep -v internal/audio) -count=1`、`golangci-lint run ./...`、`openspec validate --all --strict`。
