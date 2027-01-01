## ADDED Requirements

### Requirement: 收听统计星期分布

`--listening-stats` 与 `--listening-stats-json` SHALL 输出按 UTC 星期统计的播放分布：固定 7 项（周一至周日，`weekday` 为 `Mon`..`Sun`，字段 `plays` 与 `duration_ms`）；无时间戳的播放不计入星期分布；`--query` 过滤生效时只统计匹配曲目。文本模式在每日统计行之后只输出有播放的星期行 `Weekday: <星期><TAB><次数><TAB><时长>`（周一在前）；JSON 增加 `weekdays` 数组，空日志为 7 项全 0。

#### Scenario: 文本星期分布

- **WHEN** 播放日志在 2026-12-30（周三）播放 2 次、2026-12-31（周四）播放 1 次，用户运行 `music-tui --listening-stats`
- **THEN** 输出含 `Weekday: Wed<TAB>2<TAB>0:06:00` 与 `Weekday: Thu<TAB>1<TAB>0:02:00`，Wed 行在前且不出现 `Mon`

#### Scenario: JSON 星期分布与过滤

- **WHEN** 用户运行 `music-tui --listening-stats-json`
- **THEN** JSON 的 `weekdays` 含 7 项，首项 `weekday` 为 `Mon`，Wed 项 `plays` 为 2
- **WHEN** 追加 `--query s:bill`
- **THEN** 只有 Thu 项 `plays` 为 1，其余为 0
