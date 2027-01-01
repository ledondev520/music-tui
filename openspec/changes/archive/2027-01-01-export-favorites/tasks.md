# Tasks

## 1. 实现

- [x] `cmd/music-tui/cli_favorites.go` / `cli_playlist.go` / `cli_args.go` / `main.go`：收藏导出到 M3U/CSV、`--csv`/`--absolute`/`--dry-run` 校验与帮助更新。

## 2. 测试与文档

- [x] 新增 `cmd/music-tui/main_favorites_export_test.go`：解析接受/拒绝、M3U/CSV/absolute/dry-run、query/sort/limit、空收藏。
- [x] 更新现有 `runListFavorites` 调用点、README、CHANGELOG。
- [x] 门禁：`gofmt -l cmd internal`、`go generate ./...`、`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race $(go list ./... | grep -v internal/audio) -count=1`、`golangci-lint run ./...`、`openspec validate --all --strict`。
