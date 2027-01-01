## ADDED Requirements

### Requirement: 收听统计连续收听天数

`--listening-stats` 与 `--listening-stats-json` SHALL 在每日统计之外输出连续收听天数：当前连续天数 SHALL 为以今日（UTC）结束、每日至少一次播放的连续 UTC 天数（今日无播放则为 0），最长连续天数 SHALL 为全部有播放日期中最长的连续天数；空日志两者均为 0。文本模式在 `Busiest day:` 之后各输出 `Current streak: <标签>` 与 `Longest streak: <标签>`（1 天为 `1 day`，其余为 `N days`），JSON 增加整数字段 `current_streak` 与 `longest_streak`。

#### Scenario: 连续天数文本输出

- **WHEN** 播放日志在 2026-12-30、2026-12-31 与今日 UTC 各有播放，用户运行 `music-tui --listening-stats`
- **THEN** 输出含 `Current streak: 3 days` 与 `Longest streak: 3 days`
- **WHEN** 播放日志为空时运行 `music-tui --listening-stats`
- **THEN** 输出含 `Current streak: 0 days` 与 `Longest streak: 0 days`

#### Scenario: 仅昨日有播放与 JSON 字段

- **WHEN** 播放日志仅在昨日（UTC）有播放
- **THEN** `current_streak` 为 0 且 `longest_streak` 为 1

#### Scenario: 中断的最长连续

- **WHEN** 播放日志日期为连续两天与另一段单独一天且今日无播放
- **THEN** `current_streak` 为 0，`longest_streak` 为 2
