## ADDED Requirements

### Requirement: 历史与统计查询过滤命令行

命令行 SHALL 允许 `--history`、`--history-json`、`--top-played`、`--top-played-json`（含 `--export-out` 导出）与 `--scrobble-export`、`--scrobble-export-json` 配合 `--query <查询>`：按与 `--search` 相同的查询语义过滤条目并保持原有默认顺序，再应用 `--sort-by-field` 与 `--limit`；文本行、`<N> history entries` / `<N> tracks` / `<N> plays` 摘要、JSON 数组与导出的 M3U 均为过滤后的结果。空白查询或与其他不支持的模式（如 `--queue-tracks --query x` 已支持除外）配对 SHALL 以 2 退出并输出可读错误，且不得修改持久化数据。

#### Scenario: 过滤最近播放与导出

- **WHEN** 历史含 X/Alpha、Y/Beta，用户运行 `--history --query "s:X"`、`--history-json --query "t:bet"` 或 `--history --query "s:X" --export-out /tmp/h.m3u`
- **THEN** 只输出 / 导出匹配的条目，摘要计数为过滤后的数量并退出 0

#### Scenario: 过滤最常播放与 scrobble

- **WHEN** 用户运行 `--top-played --query "s:X" --limit 1`、`--top-played-json --query "t:alp"` 或 `--scrobble-export --query "s:X"`
- **THEN** 只输出匹配条目（再按 `--limit` 截断），`<N> plays` 为过滤后的条数并退出 0

#### Scenario: 参数错误

- **WHEN** 用户运行 `--history --query " "` 或 `--top-played --query "x" --stats`
- **THEN** 以 2 退出并输出可读错误
