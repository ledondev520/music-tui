## 1. Store

- [x] 1.1 `internal/store/history.go`: 新增 `RestorePlayStats`（事务内重建 `track_stats`，保留计数与时间戳）。
- [x] 1.2 store 往返测试。

## 2. TUI

- [x] 2.1 `state.go`、`top_played.go`、`keymap.go`、`i18n.go`: `top_played.undo_clear`（`u`）、清空快照、恢复与过期提示。
- [x] 2.2 `top_played_undo_test.go`: 恢复、超时、无快照、新播放失效、过滤态、键位。

## 3. 验证

- [x] 3.1 刷新 README 与 goldens；全套门禁。
- [x] 3.2 CHANGELOG；归档；`openspec validate --all --strict`。
