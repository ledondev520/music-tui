## 1. 存储

- [x] 1.1 `internal/store/history.go`: `RemovePlayHistory`；`history_test.go` 用例（移除后历史减少、统计不变、空 ID 无操作、未知 ID 无操作）。

## 2. TUI

- [x] 2.1 `keymap.go` / `keymap_display.go` / `i18n.go`: `replay.remove` 与 `x` 绑定、footer 槽位、中英文案。
- [x] 2.2 `recent.go`: `actionReplayRemove`、`cmdRemovePlayHistory`；过滤态/光标夹紧。

## 3. 测试与文档

- [x] 3.1 `internal/tui/recent_remove_test.go` 并更新既有 footer 测试；刷新 golden 与 README；CHANGELOG。
- [x] 3.2 全套门禁；规格归档。
