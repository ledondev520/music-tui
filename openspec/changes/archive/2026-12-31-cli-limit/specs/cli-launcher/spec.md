## ADDED Requirements

### Requirement: 历史与统计命令行条数限制

命令行 SHALL 支持 `--limit <N>` 修饰旗标，仅可配合 `--history`、`--history-json`、`--top-played` 或 `--top-played-json` 使用：只输出（及 `--export-out` 导出）排序后的前 N 条（N 为正整数）；未提供时行为不变。N 非正整数、`--limit` 未搭配上述四种模式或与其他一次性模式同用时 SHALL 以退出码 2 退出并输出可读错误；SHALL NOT 修改持久化数据。

#### Scenario: 限制最近播放条数

- **WHEN** 最近播放历史含 3 首曲目，用户运行 `music-tui --history --limit 2`
- **THEN** 只输出 2 行曲目与 `2 history entries` 并退出 0
- **WHEN** 用户运行 `--history-json --limit 2`
- **THEN** JSON 数组含 2 项

#### Scenario: 排序后截断与导出

- **WHEN** 用户运行 `music-tui --top-played --sort-by-field title --limit 1 --export-out /tmp/t.m3u`
- **THEN** `/tmp/t.m3u` 仅含按标题排序后的第一首曲目，并打印 `Exported 1 tracks to /tmp/t.m3u`

#### Scenario: 非法条数

- **WHEN** 用户传入 `--history --limit 0`、`--history --limit -1`、`--limit 2`（未搭配模式）或 `--stats --limit 2`
- **THEN** 以 2 退出并输出可读错误
