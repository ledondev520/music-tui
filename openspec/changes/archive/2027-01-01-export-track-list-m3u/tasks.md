# Tasks

## 1. 键位与导出

- [x] `internal/tui/keymap.go` 新增 `actionExportM3U` 绑定；`internal/tui/i18n.go` 增补中英文文案；`internal/tui/context_local.go` 与 `internal/tui/context_playlist.go` 的 `OnExtraKeys` 处理导出。
- [x] 测试：`go test ./internal/tui -run 'TrackListExport|Keymap|Golden' -count=1`。

## 2. 规格与文档

- [x] 更新 specs、`README.md`、`CHANGELOG.md`，`go generate ./...` 刷新键位表。
- [x] 门禁：`gofmt -l cmd internal`、`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race $(go list ./... | grep -v internal/audio) -count=1`、`golangci-lint run ./...`、`openspec validate --all --strict`。
