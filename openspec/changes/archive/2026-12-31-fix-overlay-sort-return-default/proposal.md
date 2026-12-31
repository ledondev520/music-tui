# Proposal: 排序循环回到默认时恢复原始顺序

## Why

规格 `playback-history`「最近播放与最常播放排序」要求排序方式在七个选项间循环，包含默认项（最近播放 / 播放次数），并且“排序 SHALL 按所选字段对当前显示的条目稳定重排”。当前实现循环回默认项时 `applyRecentSort(recentSortRecent)` / `applyTopPlayedSort(topPlayedSortCount)` 直接 `return`（`recent_top_sort.go:131` 注释称调用方只传非默认顺序，但 `handleRecentSort` / `handleTopPlayedSort` 会循环回默认并传入），于是列表保持上一字段的排序而非恢复默认顺序，与规格不符，也与关闭浮层后恢复默认的行为不一致。

## What Changes

- `applyRecentSort` 在 `order == recentSortRecent` 时按 `recentTimes` 降序稳定重排（时间相同保持原相对顺序，与历史写入顺序一致），而不是保留当前顺序。
- `applyTopPlayedSort` 在 `order == topPlayedSortCount` 时按播放次数降序、次数相同按最近播放时间降序稳定重排，而不是保留当前顺序。
- 补齐测试：循环七次后回到默认时顺序恢复；连同 `TestRecentSortAllFields` / `TestTopPlayedSortAllFields` 一起覆盖全部字段。
- 更新 README 无需变化；`--help` 无关；无 CLI 影响。

## Capabilities

- `playback-history`: 明确排序循环回到默认项时恢复默认顺序。

## Impact

- 受影响代码：`internal/tui/recent_top_sort.go`、`internal/tui/recent_top_played_sort_test.go`。
- 不改变其他排序字段、撤销逻辑或持久化数据。

## Non-Goals

- 不改变关闭浮层时的默认恢复逻辑。
- 不改动 CLI 排序。
