## ADDED Requirements

### Requirement: 收听统计小时分布

`--listening-stats` 与 `--listening-stats-json` SHALL 输出按 UTC 小时统计的播放分布：固定 24 项（`00`..`23`，字段 `hour`、`plays`、`duration_ms`）；无时间戳的播放不计入小时分布；`--query` 过滤与 `--listening-stats-days` 窗口生效时只统计匹配且窗口内的播放。文本模式 SHALL 在星期行之后只输出有播放的小时行 `Hour: <HH><TAB><次数><TAB><时长>`（00 在前）；JSON SHALL 增加 `hours` 数组，空日志为 24 项全 0。

#### Scenario: 文本小时分布

- **WHEN** 播放日志在 09:00（UTC）播放 1 次、10:00 与 11:00 各播放 1 次，用户运行 `music-tui --listening-stats`
- **THEN** 输出含 `Hour: 09<TAB>1<TAB><时长>`、`Hour: 10<TAB>1<TAB><时长>` 与 `Hour: 11<TAB>1<TAB><时长>`，按小时升序且不出现 `Hour: 00`
- **AND** `Hour:` 行在 `Weekday:` 行之后、`Top:` 行之前

#### Scenario: JSON 小时分布与过滤

- **WHEN** 用户运行 `music-tui --listening-stats-json`
- **THEN** JSON 的 `hours` 含 24 项，首项 `hour` 为 `00`，`10` 项 `plays` 为 1
- **WHEN** 播放日志为空时运行 `music-tui --listening-stats-json`
- **THEN** JSON 含 `"hours": [` 且 24 项播放次数均为 0
