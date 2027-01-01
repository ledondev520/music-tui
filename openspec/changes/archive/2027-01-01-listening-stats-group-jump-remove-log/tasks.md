# Tasks

## 1. 实现

- [x] `internal/tui/listening_stats.go`：`c` 在组行定位；`x` 支持组行整组移除播放日志并撤销。

## 2. 测试与文档

- [x] 新增测试：`c` 命中艺术家/专辑/曲风组行与未命中；`x` 在组行移除整组日志、`u` 撤销恢复、无日志无操作、Top tracks 单曲行为不变。
- [x] 更新 specs、`README.md`、`CHANGELOG.md`。
- [x] 门禁：`gofmt -l cmd internal`、`go generate ./...`、`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race $(go list ./... | grep -v internal/audio) -count=1`、`golangci-lint run ./...`、`openspec validate --all --strict`。
