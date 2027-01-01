# Proposal: remove-play-log-by-path

## Why

播放历史与累计播放统计都支持按曲目路径逐条移除（`--remove-history`、`--remove-stats`，TUI 浮层内为 `x` + `u` 撤销），但追加播放日志只有整体清空 `--clear-play-log` 或 TUI 清空 + 撤销，无法剔除某首曲目造成的所有播放记录（例如测试用曲目或误播）。收听统计的日期、星期、小时、连续天数与各类排行都来自播放日志，缺少按曲目粒度清理会让统计长期被个别曲目污染。

## What Changes

- `store` 新增 `RemovePlayLogTrack(trackID string) (int, error)`：删除 `play_log` 中该 `track_id` 的全部行并返回删除行数；空 ID 无操作返回 0；不影响 `play_history`、`track_stats` 与其他表。
- 命令行新增可重复旗标 `--remove-play-log <路径>`：打开本地数据库后按清理后路径匹配曲库曲目，逐个调用 `RemovePlayLogTrack`，打印 `Removed N play-log entries`（N 为实际删除的播放日志行数，重复出现同一路径只计一次）；未匹配曲库或没有日志行的路径静默跳过；`--dry-run` 打印 `Would remove N play-log entries` 且不写入；空白路径、无值或与其他一次性模式同用退出码 2；读写失败退出码 1。
- 帮助文本归入 History & stats 分组；该模式不计入对其他模式的互斥配对之外的任何松绑定，并更新 `TestHelpIsGroupedAndComplete` 旗标清单。

## Capabilities

- `cli-launcher`：新增「按曲目移除播放日志命令行」需求。

## Non-Goals

- 不新增 TUI 浮层中的逐曲目移除动作（本轮仅 store + CLI）。
- 不改变 `--clear-play-log` 语义与输出。

## Impact

- `internal/store/history.go`、`cmd/music-tui/cli_args.go`、`cmd/music-tui/cli_history.go`、`cmd/music-tui/main.go`、测试、README、CHANGELOG；规格 `cli-launcher`。
