# Proposal: undo-recent-top-played-sort

## Why

374 轮为最近播放与最常播放浮层加入了 `o` 按字段排序（`replay.sort` / `top_played.sort`），但按错时只能循环一圈回到默认，排序结果本身没有撤销入口。同层的其他会改变显示顺序的操作（移除、清空）都已有 5 秒 `u` 撤销；按字段排序后 `u` 应可一键恢复排序前的顺序（最近播放的最新在前 / 最常播放的次数降序）与光标位置。

## What Changes

- 最近播放浮层：触发 `replay.sort` 后 5 秒内触发 `replay.undo`（`u`）SHALL 恢复正常排序顺序（最新在前）并把光标放回排序前的选中曲目，显示本地化恢复提示；`u` 原语义（撤销最近一次清空/移除）在无排序快照时保持不变；两种快照共用同一 5 秒槽位，新的清空/移除或排序覆盖旧快照。
- 最常播放浮层：触发 `top_played.sort` 后 5 秒内触发 `top_played.undo_clear`（`u`）SHALL 恢复播放次数降序（次数相同按最近播放时间降序）并把光标放回排序前的选中曲目；与撤销清空统计共用槽位。
- 排序后又改变了列表（再次排序、移除、清空）时旧排序快照失效并提示撤销已过期；重复触发 `sort` 只撤销最近一次排序之前的顺序？——设计：排序快照记录排序前的显示顺序（按 ID 序列）与光标 ID，`u` 直接恢复该序列；再次排序覆盖快照（撤销回到第二次排序前，而非默认序）。
- 规格：`playback-history` 的「最近播放与最常播放排序」需求补充 `u` 撤销行为与场景。

## Capabilities

- `playback-history`

## Impact

- `internal/tui/recent.go`、`top_played.go`、`recent_top_sort.go`、`state.go`；新增 `recent_top_sort_undo_test.go`。
