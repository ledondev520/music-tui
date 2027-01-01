# Tasks

## 1. 实现

- [x] `internal/tui/listening_stats.go`：抽出共享 `toggleFavoriteGroup(ids, label)`。
- [x] `internal/tui/duplicates.go` / `keys.go`：重复报告浮层 `L` 走整组收藏；`likeTarget` 调整。

## 2. 测试与文档

- [x] 新增测试：整组收藏（全部未收藏 -> 全部加入；任一已收藏 -> 移出全部已收藏；混合成员）与空组无操作；更新现有重复浮层收藏相关断言。
- [x] 更新 specs、`README.md`、`CHANGELOG.md`。
- [x] 门禁：`gofmt -l cmd internal`、`go generate ./...`、`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race $(go list ./... | grep -v internal/audio) -count=1`、`golangci-lint run ./...`、`openspec validate --all --strict`。
