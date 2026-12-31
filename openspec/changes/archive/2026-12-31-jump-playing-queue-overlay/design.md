# Design

- `keymap.go` 中 `actionJumpPlaying` 的 scopes 追加 `scopeOverlayQueue`、`scopeOverlayRecent`、`scopeOverlayTopPlayed`；`c` 在这些浮层当前未绑定（核对：队列/最近/最常浮层无 `c` 绑定），不与现有冲突。
- `handleQueueAction` 新增 `case actionJumpPlaying`：`a.jumpQueueToPlaying()`——无 `currentTrack` 显示 `no_track_selected`；否则在显示视图里找 ID（`a.cursor = pos`；过滤态遍历 `qFiltered` 映射；未找到显示 `track_not_in_list`）；`keepQueueCursorVisible()`。
- `handleRecentAction` 新增 `case actionJumpPlaying`：`a.jumpRecentToPlaying()`——无 `currentTrack` → `no_track_selected`；在 `recentTracks`（过滤时遍历 `rFiltered` 显示位置）查 ID → 设置 `recentCursor`、`keepRecentCursorVisible()`；否则 `track_not_in_list`。
- `handleTopPlayedAction` 新增 `case actionJumpPlaying`：`a.jumpTopPlayedToPlaying()`——同上，遍历 `tpEntries[i].Track.ID`。
- 过滤态：若匹配行不含播放曲目，`track_not_in_list` 提示而不清除过滤（保持既有语义一致：本地列表的 `jump` 也是找不到即提示）。
- 无需新 i18n 键；帮助 golden/README 刷新（浮层页脚/帮助表对 `nav.jump_playing` 的描述列出新作用域）。

## Verification

- 新增 `internal/tui/jump_playing_overlay_test.go`：队列浮层 `c` 定位（含过滤态、缺失条目、无播放提示）；最近/最常浮层 `c` 定位与提示；键位解析 `c` 在三个作用域返回 `nav.jump_playing`。
- 全套门禁。
