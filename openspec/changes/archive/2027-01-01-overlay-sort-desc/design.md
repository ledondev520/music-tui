# 设计

- `recent.go`/`state.go`：`recentSortDesc bool`；`applyRecentSort(order)` 末尾若 `recentSortDesc` 则反转 `recentTracks` 与并行 `recentTimes`（`restoreRecentDefaultOrder` 后同理）；新增 `toggleRecentSortDesc()` 捕获 `undoOverlaySort` 快照（与 `handleRecentSort` 相同逻辑抽取 `captureOverlaySortUndo`）、翻转标志、重放当前 `a.recentSort`、状态 `sort_desc_on/off`。
- `top_played.go` 同理：`tpSortDesc bool`；`applyTopPlayedSort(order)` 末尾反转 `a.tpEntries`；`toggleTopPlayedSortDesc()`。
- `duplicates.go`：`dupSortDesc bool`；`rebuildDuplicatesDisplay` 排序后若 `dupSortDesc` 反转 `order`（身份顺序同样反转）；`handleDuplicatesSortDesc()` 翻转并重建、钳制光标、状态 `sort_desc_on/off`；`openDuplicatesOverlay` 与 `closeOverlay` 重置 `dupSortDesc=false`；`render_overlays.go` 标题徽标在倒序时追加 `" " + T("sort_desc_suffix")`（排序为身份但倒序时也显示 `Identity ↓`？— 采用：`a.dupSort != duplicatesSortIdentity || a.dupSortDesc` 时显示徽标）。
- `keymap.go`：三个 ActionID 与 `O` 绑定（`scopeOverlayRecent` / `scopeOverlayTopPlayed` / `scopeOverlayDuplicates`，`groupObject`，优先级 39）；`recent.go`/`top_played.go`/`duplicates.go` 的 handler switch 增加对应 case。
- i18n：`action_replay_sort_desc`、`action_top_played_sort_desc`、`action_duplicates_sort_desc`。

## 文档职责

- 行为契约：`openspec/specs/playback-history/spec.md`、`openspec/specs/keybinding-system/spec.md`。
- 用户文档：`README.md` 功能表与生成键位表。
- 变更记录：`CHANGELOG.md`。
