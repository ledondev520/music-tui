# Proposal: listening-stats-remove-playlog

## Why

上一轮为命令行新增了按曲目移除播放日志（`--remove-play-log`）与 `store.RemovePlayLogTrack`，TUI 收听统计浮层目前只有整体清空 + 撤销；用户在浮层看到某首曲目（例如误播或测试用曲目）污染了统计时，无法就地把它的全部播放日志行删掉并撤销。最近播放与最常播放浮层都支持 `x` 逐条移除 + 5 秒 `u` 撤销，收听统计浮层缺少对等的逐曲目移除能力。

## What Changes

- 收听统计浮层新增 `x`（`listening_stats.remove_playlog`）：删除光标所选最常播放曲目的全部播放日志行（内存快照与通过 `store.RemovePlayLogTrack` 持久化），随即按当前 `/` 过滤与 `d` 时间窗口重算统计，状态栏显示本地化移除提示（含曲目标题）；若该曲目仍有过滤/窗口内的排行位置光标夹紧；空列表或无光标曲目时无操作。
- 复用 `u`（`listening_stats.undo_clear`）：5 秒内撤销 SHALL 把被移除的该曲目日志行恢复到清空/移除前的位置（保持原始时间戳），重算统计并恢复光标/滚动，持久化写回；超时、无快照或日志已变化时提示撤销已过期且不写库。清空与逐曲目移除共用同一撤销槽（最新操作覆盖旧快照）。
- 撤销快照 `undoPlayLog` 扩展为可按行索引恢复（清空为整批快照，移除记录被删行集合），新增 `store.RestorePlayLog` 已可直接写回（行集合按原始顺序重插；实现时对移除撤销追加该曲目行并保持时间顺序）。
- 帮助/README 键位表与新 i18n 文案同步。

## Capabilities

- `playback-history`：新增「收听统计浮层按曲目移除播放日志与撤销」需求。
- `keybinding-system`：新增「收听统计浮层按曲目移除键位」需求。

## Non-Goals

- 不改变 `C` 清空整体日志的行为。
- 不改变命令行 `--remove-play-log`。

## Impact

- `internal/tui/listening_stats.go`、`internal/tui/state.go`、`internal/tui/keymap.go`、`internal/tui/i18n.go`、README、测试与规格。
