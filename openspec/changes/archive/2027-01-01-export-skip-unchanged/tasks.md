# Tasks

## 1. 实现

- [x] `cmd/music-tui/cli_common.go`：`writeTrackListChecked` / `writeTracksCSVChecked` 与未变化判定。
- [x] 各导出调用点改用 checked 版本并输出 `Unchanged <path> (N tracks)`。

## 2. 测试与文档

- [x] 新增 `cmd/music-tui/main_export_unchanged_test.go`：重复导出同内容输出 `Unchanged`、修改内容后重新写出、dry-run 不受影响、CSV 与 M3U。
- [x] 更新 README、CHANGELOG。
- [x] 门禁：`gofmt -l cmd internal`、`go generate ./...`、`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race $(go list ./... | grep -v internal/audio) -count=1`、`golangci-lint run ./...`、`openspec validate --all --strict`。
