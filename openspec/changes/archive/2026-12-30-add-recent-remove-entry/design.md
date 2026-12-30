# Design

## 存储

- `RemovePlayHistory(trackID string) error`：空 ID 返回 nil；`DELETE FROM play_history WHERE track_id = ?`；不影响 `track_stats`。返回包裹错误。

## TUI

- `actionReplayRemove ActionID = "replay.remove"`，`x`，`scopeOverlayRecent`，groupObject，rank 46，LabelKey `queue_remove`（已存在："Remove" / "移除"），DescKey `action_replay_remove`（"Remove from history" / "从历史中移除"）。
- `handleRecentAction` `case actionReplayRemove`：
  - `idx := a.recentIndexOf(a.recentCursor)`；`idx < 0` 返回 nil。
  - `t := a.recentTracks[idx]`；从 `recentTracks` 与 `recentTimes` 同步删除下标 idx（`slices.Delete` 或 append 切片拷贝）；`refreshRecentFilter()`；`clampRecentCursor()`；`keepRecentCursorVisible()`；状态栏 `fmt.Sprintf(T("recent_removed"), t.DisplayTitle())` 2 秒过期；返回 `a.cmdRemovePlayHistory(t.ID)`。
  - 过滤态下显示光标映射到真实下标，删除后按过滤重算显示光标。
- `cmdRemovePlayHistory(trackID)` 调用 `st.RemovePlayHistory`（st 为 nil 时返回 noopMsg）。
- footerSlots[scopeOverlayRecent] = `{actionReplayPlaySel, actionQueueAppend, actionReplayRemove, actionReplayClear, actionReplayClose}`（5 槽；非空时按此顺序，空时仅 Close）。
- 现有测试 `TestRecentFooterHasQueueAndLikeWhenNonEmpty` 需同步更新：`L` 不再在 footer 但仍在 scope 绑定。
- i18n：`recent_removed` = "Removed %s" / "已移除 %s"；`action_replay_remove` = "Remove from history" / "从历史中移除"。
