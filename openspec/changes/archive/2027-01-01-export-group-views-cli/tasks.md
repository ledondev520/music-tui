# Tasks

## 1. 批量导出实现

- [x] 在 `cmd/music-tui/cli_library.go` 新增 `runExportAlbumGroups` 与 `runExportArtistGroups`（含 CSV/绝对路径/试运行/唯一命名）。
- [x] 在 `cmd/music-tui/cli_args.go` 注册 `--export-albums`、`--export-artists`，放宽 `--export-dir` 配对，接入模式计数、互斥、`--query` / `--sort-by` / `--limit` / `--absolute` / `--csv` / `--dry-run` 校验；`main.go` 分发。
- [x] 测试：`go test ./cmd/music-tui -run 'ExportAlbums|ExportArtists|HelpIsGroupedAndComplete|ExportAllPlaylists' -count=1`。

## 2. 规格与文档

- [x] 更新 `openspec/specs/cli-launcher/spec.md`、`README.md`、`CHANGELOG.md`。
- [x] 门禁：`gofmt -l cmd internal`、`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race $(go list ./... | grep -v internal/audio) -count=1`、`golangci-lint run ./...`、`openspec validate --all --strict`。
