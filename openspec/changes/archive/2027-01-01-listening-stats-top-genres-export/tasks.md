# Tasks

## 1. 存储与 CLI

- [x] `internal/store/listening_stats.go`：导出 `ListeningStatsGenreLabel`，新增 `ListeningStatsGenreTracks`。
- [x] `cmd/music-tui/cli_args.go` / `cli_stats.go` / `main.go`：新增 `--listening-stats-export-genres` 解析、校验、帮助文本、分派与 `runListeningStatsExportGenres`。

## 2. TUI

- [x] `internal/tui/listening_stats.go`：光标与组解析覆盖 Top genres 行，操作复用现有组行逻辑。
- [x] `internal/tui/render_listening_stats.go`：曲风行收藏标记与选中样式。

## 3. 测试与文档

- [x] 新增/更新测试：`internal/store` 曲风曲目顺序、`cmd/music-tui` 曲风导出解析与输出、`internal/tui` 曲风组行操作与收藏标记；更新现有导航/收藏标记断言。
- [x] 更新 specs、`README.md`、`CHANGELOG.md`。
- [x] 门禁：`gofmt -l cmd internal`、`go generate ./...`、`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race $(go list ./... | grep -v internal/audio) -count=1`、`golangci-lint run ./...`、`openspec validate --all --strict`。
