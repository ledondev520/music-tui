## ADDED Requirements

### Requirement: 播放日志原文查看

命令行 SHALL 支持只读模式 `--play-log` 与 `--play-log-json`（两者互斥且不能与其他模式同用，否则以退出码 2 退出）：按时间倒序列出追加播放日志中曲库仍存在的每一条播放记录（重复播放各占一条）。文本模式每条输出 `<played_at><TAB><艺术家><TAB><标题><TAB><专辑>`（时间为 UTC RFC3339，缺失为 `-`），最后一行输出 `<N> plays`；JSON 模式输出数组，每项含 `track_id`、`artist`、`title`、`album`、`path`、`duration_ms`、`format`、`played_at`（缺失为 `null`），空日志为 `[]`。两种模式 SHALL 支持 `--days <N>` 时间窗口、`--query <查询>` 过滤与 `--limit <N>` 截断；`--play-log` 文本在无记录时输出 `0 plays`。

#### Scenario: 列出全部播放记录

- **WHEN** 播放日志记录曲目 A 播放 2 次、曲目 B 播放 1 次（较新在前），用户运行 `music-tui --play-log`
- **THEN** 输出 3 行按时间倒序的记录，最后一行打印 `3 plays`
- **WHEN** 用户运行 `music-tui --play-log-json --limit 2`
- **THEN** 输出 2 项 JSON，第一项为最近一次播放的曲目

#### Scenario: 窗口与查询叠加

- **WHEN** 用户运行 `music-tui --play-log --days 1`
- **THEN** 只输出今日（UTC）的播放记录
- **WHEN** 用户运行 `music-tui --play-log-json --query s:bill`
- **THEN** 只输出匹配 Bill 的播放记录

#### Scenario: 空日志与冲突

- **WHEN** 播放日志为空时运行 `music-tui --play-log`
- **THEN** 只打印 `0 plays`
- **WHEN** 同时传入 `--play-log` 与 `--play-log-json` 或 `--stats`
- **THEN** 以退出码 2 退出并输出可读错误
