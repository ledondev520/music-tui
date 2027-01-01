# Tasks

## 1. 实现

- [x] `internal/library/csvlist.go`：`ParseCSVReader` / `ParseTrackListFile` 与路径解析。
- [x] `cmd/music-tui/cli_playlist.go` / `cli_queue.go` / `cli_args.go`：导入模式改用分派解析、目录扫描 `.csv`、帮助更新。

## 2. 测试与文档

- [x] `internal/library/csvlist_test.go`：表头/无表头、引号与逗号、相对路径、去重、坏 CSV。
- [x] 新增 `cmd/music-tui/main_import_csv_test.go`：导入歌单与队列的 CSV 路径、批量目录混合 m3u/csv、dry-run、帮助。
- [x] 更新 README、CHANGELOG。
- [x] 门禁：`gofmt -l cmd internal`、`go generate ./...`、`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race $(go list ./... | grep -v internal/audio) -count=1`、`golangci-lint run ./...`、`openspec validate --all --strict`。
