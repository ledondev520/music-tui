# Proposal: listening-stats-clear-playlog-undo

## Why

收听统计浮层（`8`）目前只能查看、过滤、切时间窗口与导出，无法在 TUI 内重置播放日志或撤销误操作；播放历史浮层与最常播放浮层都提供清空 + 5 秒内撤销，`--clear-play-log` 也只在命令行可用。此外 `store` 没有把已读取的播放日志行写回的能力，也无法在不重读数据库的情况下撤回一次清空。

## What Changes

- `store` 新增 `RestorePlayLog(rows []PlayHistoryEntry)`：单事务按最旧在前重插播放日志行（保留原始时间戳，零时间戳行保持零），不清空其他表。
- TUI 收听统计浮层新增 `listening_stats.clear_playlog` 绑定到 `C`：
  - 清空当前已加载的播放日志快照并调用 `ClearPlayLog()`，显示本地化清空提示；保留最近播放、累计统计、曲库、歌单与设置不变。
  - 记录 5 秒撤销快照（清空前的原始行、清空后预期为空、原光标与滚动位置）；`u`（`listening_stats.undo_clear`，同为 5 秒窗口）恢复全部行并按当前过滤/时间窗口重算统计，光标与滚动回到原位，显示本地化恢复提示。
  - 超过 5 秒、无撤销记录或清空后日志已变化（例如新播放写入）时撤销不写库并显示本地化撤销已过期提示。
  - 空日志触发 `C` 无操作；在搜索输入框打开时 `C` 仍作为查询字符输入，不解析为清空动作。
- 新增双语 i18n 键（动作描述、清空/恢复/撤销过期提示），并更新 README 生成键位表与帮助浮层。

## Capabilities

- `playback-history`：新增「收听统计浮层清空播放日志与撤销」需求。
- `keybinding-system`：新增「收听统计浮层清空与撤销键位」需求。
- `cli-launcher`：不改行为；补一条 `--clear-play-log` 与 TUI 清空等价的说明性场景（可选，无行为变化）。

## Non-Goals

- 不改 `--clear-play-log` 命令行输出与退出码。
- 不实现单条播放日志行的逐行删除（本轮只做清空 + 撤销）。
- 不改变最近播放浮层/最常播放浮层的清空与撤销语义。

## Impact

- `internal/store/history.go`、`internal/tui/listening_stats.go`、`internal/tui/state.go`、`internal/tui/keymap.go`、`internal/tui/i18n.go`、`internal/tui/keys.go`（状态栏清理如需要）、`README.md`、相关测试与规格。
