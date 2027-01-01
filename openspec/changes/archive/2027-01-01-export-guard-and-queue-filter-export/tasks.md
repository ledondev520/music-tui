# Tasks

## 1. 批量导出去重

- [x] `internal/library/m3u.go` 新增 `FormatM3U`（与 `WriteM3U` 同一编码），`cmd/music-tui/cli_library.go` 的 `writeGroupExportDir` 与 `cmd/music-tui/cli_playlist.go` 的 `runExportAllPlaylists`、`internal/tui/actions_playlist.go` 的 `cmdExportGroups` 在唯一命名前比较已有文件内容。
- [x] 测试：`go test ./cmd/music-tui ./internal/tui -run 'Export.*(All|Group|Album|Artist|Genre)' -count=1`。

## 2. 队列浮层过滤导出

- [x] `internal/tui/queue.go` 的 `actionQueueExport` 按 `queueViewLen`/`queueIDAt` 导出显示条目。
- [x] 测试：`go test ./internal/tui -run 'QueueExport' -count=1`。

## 3. 规格与文档

- [x] 更新 specs、`README.md`、`CHANGELOG.md`。
- [x] 门禁：`gofmt -l cmd internal`、`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race $(go list ./... | grep -v internal/audio) -count=1`、`golangci-lint run ./...`、`openspec validate --all --strict`。
