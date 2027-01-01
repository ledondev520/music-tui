# Tasks

## 1. 分组聚合与输出

- [x] 在 `cmd/music-tui/cli_library.go` 新增 `albumListGroup`、`artistListGroup`、`collectAlbumList`、`collectArtistList`、`filterAlbumList`、`sortAlbumList`、`sortArtistList` 与四个运行函数。
- [x] 在 `cmd/music-tui/cli_args.go` 注册 `--list-albums`、`--list-albums-json`、`--list-artists`、`--list-artists-json`，接入模式计数、互斥、`--query` / `--sort-by` / `--limit` 校验与补全候选；`main.go` 分发。
- [x] 测试：`go test ./cmd/music-tui -run 'ListAlbums|ListArtists|HelpIsGroupedAndComplete|Completion' -count=1`。

## 2. 规格与文档

- [x] 更新 `openspec/specs/cli-launcher/spec.md`、`README.md`、`CHANGELOG.md`。
- [x] 门禁：`gofmt -l cmd internal`、`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race $(go list ./... | grep -v internal/audio) -count=1`、`golangci-lint run ./...`、`openspec validate --all --strict`。
