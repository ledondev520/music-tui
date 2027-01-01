## ADDED Requirements

### Requirement: 按曲目移除播放日志命令行

命令行 SHALL 支持可重复旗标 `--remove-play-log <路径>`：打开本地数据库后按清理后路径把匹配曲库曲目的全部追加播放日志行删除，打印 `Removed N play-log entries` 并以 0 退出（N 为实际删除的日志行数；同一路径重复提供只计一次）；未匹配曲库或没有日志行的路径 SHALL 静默跳过；最近播放历史、累计播放统计、曲库、歌单与设置 SHALL NOT 被修改。`--dry-run` SHALL 打印 `Would remove N play-log entries` 且不写入。空白路径、缺少路径值或与其他一次性模式同用 SHALL 以退出码 2 退出；读写失败以 1 退出且不改动日志。帮助输出 SHALL 列出该选项。

#### Scenario: 移除指定曲目的日志行

- **WHEN** 播放日志含 a 的 2 行与 b 的 1 行，用户运行 `music-tui --remove-play-log /m/a.mp3 --remove-play-log /m/unknown.mp3`
- **THEN** 打印 `Removed 2 play-log entries` 且退出 0，播放日志只剩 b，播放历史与累计统计不变

#### Scenario: 干跑与重复路径

- **WHEN** 用户运行 `--remove-play-log /m/a.mp3 --remove-play-log /m/a.mp3 --dry-run`
- **THEN** 打印 `Would remove 2 play-log entries` 且播放日志不变

#### Scenario: 参数错误

- **WHEN** 用户传入 `--remove-play-log ""` 或同时传入 `--remove-play-log /m/a.mp3` 与 `--clear-play-log`
- **THEN** 以退出码 2 退出并输出可读错误
