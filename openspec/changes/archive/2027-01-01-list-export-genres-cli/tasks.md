# Tasks

## 1. 曲风分组实现

- [x] `cmd/music-tui/cli_library.go` 新增 `genreListGroup`、`collectGenreGroups`、`filterGenreGroups`、`sortGenreGroups`、`runListGenres`、`runListGenresJSON`、`runExportGenreGroups`。
- [x] `cmd/music-tui/cli_common.go` 新增 `validGenreListSortBy`；`cmd/music-tui/cli_args.go` 注册 `--list-genres`、`--list-genres-json`、`--export-genres` 并接入修饰旗标与互斥；`main.go` 分发。
- [x] 测试：`go test ./cmd/music-tui -run 'Genres|HelpIsGroupedAndComplete' -count=1`。

## 2. 规格与文档

- [x] 更新 `openspec/specs/cli-launcher/spec.md`、`README.md`、`CHANGELOG.md`。
- [x] 门禁：`gofmt -l cmd internal`、`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race $(go list ./... | grep -v internal/audio) -count=1`、`golangci-lint run ./...`、`openspec validate --all --strict`。
