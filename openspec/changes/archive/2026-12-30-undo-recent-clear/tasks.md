## 1. Store

- [x] 1.1 `internal/store/history.go`: 新增 `PlayHistoryEntry` 与 `RestorePlayHistory`（事务内按原始时间戳重建条目）。
- [x] 1.2 新增 store 往返测试。

## 2. TUI

- [x] 2.1 `state.go`、`recent.go`、`keymap.go`、`i18n.go`: `replay.undo`（`u`）、清空/移除快照、恢复与过期提示。
- [x] 2.2 `recent_undo_test.go`: 清空/移除撤销、原位与时间戳、超时、覆盖、过滤态、新播放失效、键位。

## 3. 验证

- [x] 3.1 刷新 README 与 goldens；全套门禁。
- [x] 3.2 CHANGELOG；归档；`openspec validate --all --strict`。
