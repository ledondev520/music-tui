## 1. 实现

- [x] 1.1 `internal/tui/keymap.go`、`i18n.go`: `replay.sort`、`top_played.sort` 动作（`o`）与文案。
- [x] 1.2 `internal/tui/state.go`: 两个浮层的排序状态字段与枚举。
- [x] 1.3 `internal/tui/recent.go`、`top_played.go`: 排序处理、重排与过滤/光标保持、关闭重置。
- [x] 1.4 `README.md`: 功能表补充。

## 2. 测试与验证

- [x] 2.1 `internal/tui/recent_top_played_sort_test.go`。
- [x] 2.2 刷新帮助 golden 与 README 键位表；全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
