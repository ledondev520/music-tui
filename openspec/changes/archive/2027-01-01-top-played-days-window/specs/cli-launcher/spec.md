## ADDED Requirements

### Requirement: 最常播放时间窗口

命令行修饰旗标 `--days <N>` SHALL 同样适用于 `--top-played` 与 `--top-played-json`：窗口生效时只保留最近一次播放在最近 `N` 个 UTC 日内（今日计为第 1 天，无最近播放时间的条目排除）的条目，并在窗口结果之上再应用 `--query`、`--sort-by-field`、`--limit` 与 `--export-out` M3U 导出。

#### Scenario: 仅今日播放过的曲目

- **WHEN** 累计播放统计中曲目 A 最近一次播放在今日 UTC、曲目 B 最近一次播放在 20 天前，用户运行 `music-tui --top-played --days 1`
- **THEN** 输出只包含曲目 A，最后一行打印 `1 tracks`
- **WHEN** 用户运行 `music-tui --top-played-json --days 30`
- **THEN** JSON 数组包含 A 与 B 两项
