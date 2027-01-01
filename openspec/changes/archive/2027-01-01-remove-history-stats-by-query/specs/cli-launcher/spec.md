## ADDED Requirements

### Requirement: 按查询移除播放历史与统计

命令行 SHALL 支持可重复的 `--remove-history-search <查询>`、`--remove-stats-search <查询>` 与 `--remove-play-log-search <查询>`：按共享搜索语义匹配曲库曲目，分别从最近播放历史、累计播放统计与追加播放日志移除匹配曲目的记录，可与对应的路径模式（`--remove-history` / `--remove-stats` / `--remove-play-log`）同用并合并匹配集合；`--dry-run` SHALL 只打印既有 `Would remove N ...` 预览且不写库；空查询、与其他一次性模式组合时退出 2；帮助输出 SHALL 列出这三个选项。

#### Scenario: 按查询移除播放历史

- **WHEN** 播放历史含 A、B、C，用户运行 `--remove-history-search g:Jazz`
- **THEN** 仅爵士曲风匹配曲目的历史记录被移除并打印 `Removed N history entries`

#### Scenario: 按查询移除统计与播放日志

- **WHEN** 用户运行 `--remove-stats-search t:Echo --dry-run` 与 `--remove-play-log-search t:Echo`
- **THEN** 分别输出 `Would remove N play stats` 预览与移除该曲目全部播放日志记录并打印 `Removed N play-log entries`

#### Scenario: 空查询与冲突

- **WHEN** 用户运行 `--remove-history-search ""` 或 `--remove-stats-search x --stats`
- **THEN** 退出 2 并向标准错误输出可读错误
