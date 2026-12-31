## ADDED Requirements

### Requirement: 移除单曲统计命令行

命令行 SHALL 支持可重复的 `--remove-stats <路径>`：打开本地数据库后按清理后路径把匹配曲库且存在累计播放统计的曲目从累计播放统计中移除，打印 `Removed N play stats` 并以 0 退出（N 为实际移除的统计条目数）；未匹配曲库或没有统计的路径 SHALL 静默跳过；播放历史 SHALL NOT 被修改。`--dry-run` 打印 `Would remove N play stats` 且不写入。空白路径或与其他一次性模式同用 SHALL 以 2 退出并输出可读错误；读写数据库失败时以 1 退出且不改动统计。帮助输出 SHALL 列出该选项。

#### Scenario: 移除指定曲目的统计

- **WHEN** 统计含 a（2 次）、b（1 次），用户运行 `music-tui --remove-stats /m/a.mp3 --remove-stats /m/unknown.mp3`
- **THEN** 统计只剩 b 并打印 `Removed 1 play stats` 且退出 0，播放历史不变

#### Scenario: 干跑

- **WHEN** 用户运行 `--remove-stats /m/a.mp3 --dry-run`
- **THEN** 打印 `Would remove 1 play stats` 且统计不变

#### Scenario: 参数错误

- **WHEN** 用户传入 `--remove-stats ""` 或同时传入 `--remove-stats /m/a.mp3` 与 `--clear-stats`
- **THEN** 以 2 退出并输出可读错误
