## ADDED Requirements

### Requirement: 时间窗口首日与跨年支持

三个时间窗口浮层在窗口为最近 1 天时 SHALL 只显示今日（UTC）的条目或播放，在窗口为最近 365 天时 SHALL 包含一年前同 UTC 日期零点及之后的条目并排除更早的条目；窗口生效时无时间戳的条目或播放记录 SHALL 排除。

#### Scenario: 最近 1 天窗口

- **WHEN** 播放日志含今日 UTC 1 次播放与昨日 UTC 1 次播放，用户在收听统计浮层切换到 `Last 1 day`
- **THEN** 总播放次数为 1
- **WHEN** 窗口为 `Last 365 days` 且日志含 364 天前与 366 天前的播放
- **THEN** 只计入 364 天前的播放
