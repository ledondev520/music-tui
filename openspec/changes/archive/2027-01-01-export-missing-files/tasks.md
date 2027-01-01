# Tasks

## 1. 实现

- [x] `cmd/music-tui/cli_args.go`：`--export-out` / `--csv` / `--absolute` 与 `--missing-files[-json]` 配对校验与帮助文本。
- [x] `cmd/music-tui/cli_library.go` / `main.go`：`runMissingFilesExport` 与分派。

## 2. 测试与文档

- [x] 新增测试：解析接受/拒绝、M3U/CSV/absolute/dry-run/query/sort/limit 导出与空清单。
- [x] 更新 specs、`README.md`、`CHANGELOG.md`。
- [x] 门禁：`gofmt -l cmd internal`、`go generate ./...`、`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race $(go list ./... | grep -v internal/audio) -count=1`、`golangci-lint run ./...`、`openspec validate --all --strict`。
