## 1. 存储

- [x] 1.1 `internal/store/history.go`: `PlayStatEntry`、`TopPlayedTracks`、`ClearPlayStats`；`history_test.go` 用例（排序、限制、缺失曲目跳过、清空）。
- [x] 1.2 `internal/tui/model.go` / `state.go`: 浮层枚举与 `TopPlayedState`。

## 2. TUI

- [x] 2.1 `internal/tui/top_played.go`: 加载消息、过滤辅助、动作处理与搜索输入处理。
- [x] 2.2 `keymap.go` / `keymap_display.go` / `i18n.go`: 动作与 `6` 绑定、footer 槽位、README 分区、中英文案。
- [x] 2.3 `keys.go` / `keys_search.go` / `update.go` / `render.go` / `render_overlays.go`: 打开/分派/转发/渲染接入。

## 3. 测试与文档

- [x] 3.1 `internal/tui/top_played_test.go`；刷新 golden 与 README；CHANGELOG。
- [x] 3.2 全套门禁；规格归档。
