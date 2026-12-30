# Proposal: undo-recent-clear

## Why

队列浮层清空/移除已有 5 秒撤销（`queue.undo_clear`），歌单移除与删除也有撤销，但最近播放浮层的 `x`（移除单条）与 `C`（清空历史）一旦执行无法恢复，误触 `C` 会丢失全部历史。成熟播放器对破坏性历史操作提供短时撤销。

## What Changes

- 最近播放浮层新增 `u`（`replay.undo`）：5 秒内撤销最近一次 `replay.clear`（恢复完整历史顺序与播放时间戳）或 `replay.remove`（把被移除条目放回原位置并恢复时间戳），并在状态栏显示本地化恢复提示。超时、无快照或历史已被改动时提示撤销已过期且不写库。
- 清空或移除后重新写入历史（成功播放新曲目）或再次执行清空/移除会覆盖旧快照；撤销只保留最近一次操作。
- 规格：`playback-history` 新增撤销需求；`keybinding-system` 新增 `replay.undo` 键位需求。

### Non-Goals

- 不改变累计播放统计（`track_stats`），不改变清空/移除的既有行为与 cursor 语义。
- 不改动数据库 schema 与版本号。

## Capabilities

- `playback-history`
- `keybinding-system`

## Impact

- `internal/store/history.go`（恢复单条历史条目）、`internal/tui/state.go`、`recent.go`、`keymap.go`、`i18n.go`。
- README 键位表与 help goldens。
