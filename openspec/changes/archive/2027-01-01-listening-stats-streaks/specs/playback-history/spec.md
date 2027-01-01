## ADDED Requirements

### Requirement: 收听统计浮层连续天数摘要

收听统计浮层 SHALL 在 `Busiest day` 摘要行之后渲染 `Current streak` 与 `Longest streak` 两行（值与 CLI 的 `current_streak` / `longest_streak` 一致，按当前 UTC 日期计算）；`/` 过滤时两行随过滤后的日期同步重算。空日志时不渲染摘要行，浮层滚动行数 SHALL 计入这两行。

#### Scenario: 浮层显示连续天数

- **WHEN** 播放日志覆盖 2026-12-30、2026-12-31 与今日 UTC，用户按 `8`
- **THEN** 浮层在 `Busiest day` 行之后显示 `Current streak` 与 `Longest streak`，值均为 3 天标签

#### Scenario: 过滤后重算

- **WHEN** 用户在浮层按 `/` 输入仅匹配昨日播放的查询
- **THEN** `Current streak` 行显示 0 天标签且 `Longest streak` 显示 `1 day`
