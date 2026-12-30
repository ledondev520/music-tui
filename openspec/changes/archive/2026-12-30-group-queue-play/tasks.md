## 1. 实现

- [x] 1.1 `internal/tui/keymap.go`、`i18n.go`: 新增 `library.queue_group_append`（`I`）、`library.queue_group_play_next`（`H`）、`library.play_group`（`P`）绑定到 `scopeGroup` 及本地化文案。
- [x] 1.2 `internal/tui/groups.go`、`queue.go`: 分组整组入队与整组播放处理。

## 2. 测试

- [x] 2.1 `internal/tui/group_queue_play_test.go`: 入队追加/下一首/去重/全部已在队列、播放进入组并开始首项、键位与 README 断言。

## 3. 验证

- [x] 3.1 `go generate ./...` 刷新 README 与帮助 goldens；全套门禁。
- [x] 3.2 CHANGELOG；归档；`openspec validate --all --strict`。
