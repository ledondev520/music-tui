# 历史与统计的逐条移除（TUI + CLI）

## Why
播放历史与累计统计目前都可以整表清空，但统计只能 `C` 一键全清；最近播放已有逐条 `x` 移除，最常播放浮层却无法移除单个曲目的播放统计。CLI 已有 `--remove-history <path>`，却没有对称的 `--remove-stats <path>`。成熟播放器（Clementine/Strawberry、foobar2000 播放统计编辑）都允许单独重置某首曲目的播放计数。

## What Changes
- TUI 最常播放浮层作用域（`overlay.top_played`）新增 `top_played.remove` 绑定到 `x`：移除光标选中曲目的累计播放统计并持久化，浮层保持打开、光标夹紧、过滤重算，显示本地化提示；纳入 5 秒撤销窗口（`top_played.undo_clear`），撤销后原位恢复统计条目、计数、最近播放时间与光标。
- 存储层新增 `RemovePlayStats(trackID)`，只删除 `track_stats` 行，不动播放历史。
- CLI 新增可重复的 `--remove-stats <路径>`（支持 `--dry-run`），输出 `Removed N play stats` / `Would remove N play stats`，与 `--remove-history` 对称；帮助、README、CHANGELOG、golden fixtures 同步。

## Capabilities
- `keybinding-system`：新增 `top_played.remove` 键位要求。
- `playback-history`：新增最常播放逐条移除与撤销要求。
- `cli-launcher`：新增 `--remove-stats` 一次性模式要求。

## Impact
- 代码：`internal/store/history.go`、`internal/tui/keymap.go`、`top_played.go`、`state.go`、`i18n.go`、`cmd/music-tui/cli_args.go`、`main.go`、`cli_history.go` 与测试、golden fixtures。
- 文档：`README.md`、`CHANGELOG.md`。

## Non-Goals
- 不改变 `--clear-stats` 与 `--remove-history` 的既有语义。
