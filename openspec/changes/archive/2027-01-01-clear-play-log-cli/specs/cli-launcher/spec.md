## ADDED Requirements

### Requirement: 清空播放日志命令行模式

命令行 SHALL 支持 `--clear-play-log` 清空追加播放日志并打印 `Cleared N play-log entries`；配合 `--dry-run` SHALL 只打印 `Would clear N play-log entries` 而不删除。清空播放日志 SHALL NOT 影响最近播放历史、累计播放统计、曲库、歌单与设置。该模式 SHALL 归入 `--help` 的 History & stats 分组并与其他模式互斥（同时传入时以退出码 2 退出）。

#### Scenario: 清空播放日志

- **WHEN** 播放日志含 3 条记录，用户运行 `music-tui --clear-play-log`
- **THEN** 输出 `Cleared 3 play-log entries`，`--listening-stats-json` 的 `total_plays` 为 0，播放历史与累计统计保持不变

#### Scenario: 预览清空

- **WHEN** 播放日志含 3 条记录，用户运行 `music-tui --clear-play-log --dry-run`
- **THEN** 输出 `Would clear 3 play-log entries` 且播放日志仍有 3 条

#### Scenario: 与其他模式互斥

- **WHEN** 用户同时传入 `--clear-play-log` 与 `--clear-history`
- **THEN** 以退出码 2 退出并在标准错误输出互斥提示
