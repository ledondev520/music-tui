# Proposal: top-played-undo-clear

## Why

最常播放浮层 `6` 的 `C` 清空统计是不可逆破坏性操作，而队列清空/移除、歌单移除/删除、最近播放清空/移除都已有 5 秒撤销（`u`）。清空累计播放统计后误触无法恢复，与其他浮层的行为不一致。

## What Changes

- 最常播放浮层新增 `u`（`top_played.undo_clear`）：5 秒内撤销最近一次 `top_played.clear`，把全部累计统计（曲目、播放次数、最近播放时间）恢复到原顺序并持久化；超时、无快照或统计已被改动（出现新播放记录）时提示撤销已过期且不写库。
- Store 新增 `RestorePlayStats(entries []PlayStatEntry) error` 在事务内按原值重建 `track_stats` 行。
- 规格：`playback-history` 新增「撤销清空播放统计」需求；`keybinding-system` 新增 `top_played.undo_clear` 键位需求。

### Non-Goals

- 不改变 `C` 清空与最近播放历史；不修改版本号或 schema。

## Capabilities

- `playback-history`
- `keybinding-system`

## Impact

- `internal/store/history.go`、`internal/tui/state.go`、`top_played.go`、`keymap.go`、`i18n.go`。
- README 键位表与 help goldens。
