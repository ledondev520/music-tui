# Proposal: listening-stats-export-artists-cli

## Why

收听统计 TUI 浮层支持 `w` 导出收听曲目与 `W` 导出常听艺术家曲目（按艺术家排行顺序），但命令行只有 `--listening-stats-export <路径>`（收听曲目），缺少与 `W` 等价的常听艺术家曲目导出，脚本无法自动化「常听艺术家歌单」。

## What Changes

- 命令行新增修饰旗标 `--listening-stats-export-artists <路径>`，只能与 `--listening-stats` 或 `--listening-stats-json` 同用（否则退出码 2）：调用 `store.ListeningStatsArtistTracks` 把常听艺术家排行中各艺术家的已播放曲目按艺术家排行顺序（同一艺术家内播放次数降序、标题升序、ID 升序）写出 M3U，遵守 `--query`、`--listening-stats-days`、`--dry-run`、`--absolute`、`--csv`；输出 `Exported N tracks to <路径>` / `Would export N tracks to <路径>`。
- 与 `--listening-stats-export` 同时提供时以退出码 2 退出（一次只能导出一个目标）。
- `--csv` 与 `--absolute` 的允许模式同步包含该旗标；帮助文本、shell 补全、README 命令行表更新。
- TUI `W` 行为不变（已等价）。

## Capabilities

- `cli-launcher`：新增「收听统计常听艺术家导出命令行」需求。
- 不修改 TUI 浮层行为（`playback-history` 无变更）。

## Non-Goals

- 不改变艺术家排行算法或已有导出。
- 不新增 JSON 输出。

## Impact

- `cmd/music-tui/cli_args.go`、`cmd/music-tui/cli_stats.go`、`cmd/music-tui/main.go`、测试、README、CHANGELOG；规格 `cli-launcher`。
