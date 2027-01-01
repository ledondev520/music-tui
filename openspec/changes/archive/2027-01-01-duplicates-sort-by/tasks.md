# Tasks

## 1. TUI 排序

- [x] `internal/tui/state.go` / `duplicates.go` / `render_overlays.go`：`duplicatesSortOrder`、`o` 循环、显示顺序索引、标题排序标签、关闭重置；`keymap.go` 新增 `duplicates.sort`（`o`）与 i18n 文案。

## 2. CLI 排序

- [x] `cmd/music-tui/cli_args.go` / `cli_stats.go` / `cli_common.go` / `main.go`：`--sort-by identity|count|quality` 对 `--duplicate-report[-json]` 及两个 M3U 导出生效；帮助与 README。

## 3. 测试与文档

- [x] 新增/更新测试：TUI 排序循环与渲染顺序、关闭重置；CLI 排序输出、校验拒绝、M3U 排序；golden 帮助更新。
- [x] 更新 specs、`README.md`、`CHANGELOG.md`。
- [x] 门禁：`gofmt -l cmd internal`、`go generate ./...`、`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race $(go list ./... | grep -v internal/audio) -count=1`、`golangci-lint run ./...`、`openspec validate --all --strict`。
