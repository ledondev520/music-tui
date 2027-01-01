# Tasks

## 1. 入队撤销核对与测试

- [x] 核对 `internal/tui/queue.go` 中 `enqueueTrackFeedback` 与整批入队路径已提交 `undoQueueEnqueueOp` 快照并在 `undoQueueClear` 中正确恢复；补充测试覆盖 `e`/`E`/整批入队后 `u` 撤销、已存在条目不入撤销、被后续操作覆盖提示过期。
- [x] 测试：`go test ./internal/tui -run 'QueueUndo|Enqueue.*Undo|Queue.*Undo' -count=1`。

## 2. 收听统计艺术家/专辑收藏标记

- [x] `internal/tui/render_listening_stats.go` 新增收藏集合辅助函数并在 Top artists / Top albums 行传入 `favMark`/`favOK`；`internal/tui/listening_stats.go` 确保切换收藏刷新。
- [x] 测试：`go test ./internal/tui -run 'ListeningStats.*Favorite' -count=1`。

## 3. 规格与文档

- [x] 更新 specs、`README.md`、`CHANGELOG.md`。
- [x] 门禁：`gofmt -l cmd internal`、`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race $(go list ./... | grep -v internal/audio) -count=1`、`golangci-lint run ./...`、`openspec validate --all --strict`。
