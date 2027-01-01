# Tasks

## 1. 实现

- [x] `internal/store/listening_stats.go`：新增 `ListeningStatsAlbumTracks`。
- [x] `cmd/music-tui/cli_args.go` / `cli_stats.go` / `main.go`：新增 `--listening-stats-export-albums` 解析、校验、帮助文本与分派；`runListeningStatsExportAlbums`。

## 2. 测试

- [x] 新增 `cmd/music-tui/main_listening_stats_albums_export_test.go`（解析接受/拒绝、M3U/CSV/absolute/dry-run/query/days 输出）与 `internal/store/listening_stats_test.go` 的专辑曲目顺序测试；更新 `main_test.go` 帮助旗标清单与分组断言。
- [x] 运行 `go test ./cmd/music-tui ./internal/store -count=1`。

## 3. 规格与文档

- [x] 更新 specs、`README.md`、`CHANGELOG.md`。
- [x] 门禁：`gofmt -l cmd internal`、`go generate ./...`、`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race $(go list ./... | grep -v internal/audio) -count=1`、`golangci-lint run ./...`、`openspec validate --all --strict`。
