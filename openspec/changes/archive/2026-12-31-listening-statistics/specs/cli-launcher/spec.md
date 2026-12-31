## ADDED Requirements

### Requirement: 收听统计命令行

命令行 SHALL 支持 `--listening-stats` 与 `--listening-stats-json`：从每次成功播放的追加日志按 UTC 日期聚合，输出总播放次数、总收听时长、最繁忙日期、按日期倒序的每日统计（`YYYY-MM-DD<TAB>次数<TAB>总时长`，JSON 数组 `days`）与播放次数最多的前 5 首曲目（JSON `top_tracks`）。两者 SHALL 支持 `--query <查询>` 只统计匹配曲目的播放，并支持 `--limit <N>` 截断每日统计行数（0 表示不限，前 5 首不受影响）。播放历史为空时文本输出计数为 0 且 `busiest_day` 为 `null`。

#### Scenario: 按日聚合

- **WHEN** 播放历史含同一曲目在 2026-12-30 播放 2 次、2026-12-31 播放 1 次，用户运行 `music-tui --listening-stats`
- **THEN** 输出 `total_plays` 为 3、`busiest_day` 为 `2026-12-30`，每日统计按日期倒序含 `2026-12-31` 与 `2026-12-30` 两行

#### Scenario: 查询与截断

- **WHEN** 用户运行 `music-tui --listening-stats-json --query "s:miles" --limit 1`
- **THEN** JSON 中只统计艺术家匹配 miles 的曲目播放且 `days` 至多 1 项切点为最新日期
