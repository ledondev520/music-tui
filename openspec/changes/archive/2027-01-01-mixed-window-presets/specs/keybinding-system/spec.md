## ADDED Requirements

### Requirement: 浮层时间窗口预置循环

最近播放、最常播放与收听统计三个浮层的时间窗口循环键位 SHALL 按固定顺序循环 6 个预置窗口：全部时间 → 最近 1 天 → 最近 7 天 → 最近 30 天 → 最近 90 天 → 最近 365 天 → 全部时间；每次触发前进一档，循环结束后回到全部时间且不显示窗口标签。

#### Scenario: 循环顺序

- **WHEN** 用户在任一时间窗口浮层连续按 5 次 `d`（或 `replay` / `top_played` / `listening_stats` 对应的窗口键）
- **THEN** 标题窗口标签依次显示 `Last 1 day`、`Last 7 days`、`Last 30 days`、`Last 90 days`、`Last 365 days`
- **WHEN** 再按一次
- **THEN** 恢复全部时间且标题不再显示窗口标签
