## 1. 存储与会话字段

- [x] 1.1 `internal/store/settings_keys.go`: `KeyQueueIDs`；`internal/tui/state.go`: `SessionState.QueueIDs`；`cmd/music-tui/main.go`: `loadSession` 解析 `queue_ids`。
- [x] 1.2 `internal/tui/app.go`: `saveSession` 写入 `queue_ids`；`internal/tui/new_app.go`: 启动恢复队列（去重、跳过缺失）。

## 2. 测试与文档

- [x] 2.1 新增 `internal/tui/queue_persist_test.go` 与 `cmd/music-tui/main_test.go` 队列解析用例；更新 `openspec/specs/playback-queue/spec.md`、`openspec/specs/settings-session/spec.md`、`ARCHITECTURE.md`、`README.md`、CHANGELOG。
- [x] 2.2 门禁：`gofmt -l cmd internal`、`go build ./...`、`go vet ./...`、`go test ./...`、`go test -race ...`、`golangci-lint run ./...`、`openspec validate persist-play-queue --strict`、归档后 `openspec validate --all --strict`。
