# Tasks

## 1. TUI 浮层曲风排序

- [x] 在 `internal/tui/state.go` 枚举新增 `recentSortGenre` 与 `topPlayedSortGenre`（置于时长之后、默认之前）。
- [x] 在 `internal/tui/recent_top_sort.go` 新增 `sortGenreCmp`、字段索引 6、标签映射到 `sort_genre`。
- [x] 补充/更新 `internal/tui/recent_top_played_sort_test.go`（完整循环第 8 步为曲风、缺失曲风排最后）。验证：`go test ./internal/tui -run 'Sort' -count=1`。

## 2. CLI `--sort-by-field genre` 与补全候选

- [x] `cmd/music-tui/cli_history.go`：`validHistorySortField` 与 `compareHistoryTracks` 加入 `genre`。
- [x] `cmd/music-tui/cli_args.go`：`--sort-by-field` 使用说明、帮助文案、错误提示、`completionValueFlags` 的 `sort-by` / `sort-by-field` 补 `genre`。
- [x] 更新 `cmd/music-tui/main_test.go`（非法字段改用 `nope`；补全期望含 `genre`；`TestRunHistoryTopSort` 增加 genre 断言）。验证：`go test ./cmd/music-tui -run 'History|Completion|Help|ParseArgs' -count=1`。

## 3. 规格与文档

- [x] 更新 `openspec/specs/playback-history/spec.md` 与 `openspec/specs/cli-launcher/spec.md`（归档时应用）。
- [x] 更新 `README.md` 的 `--sort-by-field` 行与 `CHANGELOG.md`。
- [x] 门禁：`gofmt -l cmd internal`、`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race $(go list ./... | grep -v internal/audio) -count=1`、`golangci-lint run ./...`、`openspec validate --all --strict`。
