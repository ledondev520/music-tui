## 1. 实现

- [x] 1.1 `internal/tui/model.go`/`state.go`: `playResultMsg.trackID`/`auto`、`playFailTried` 字段。
- [x] 1.2 `internal/tui/actions_playback.go`: auto 播放命令、`cmdSkipAfterFailure`；`update.go` 错误分支与成功清空。
- [x] 1.3 `README.md`: 功能表补充。

## 2. 测试与验证

- [x] 2.1 `internal/tui/skip_failed_tracks_test.go`。
- [x] 2.2 全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
