## ADDED Requirements

### Requirement: 移除单条历史命令行

命令行 SHALL 支持可重复的 `--remove-history <路径>`：打开本地数据库后按清理后路径把匹配曲库曲目的条目从持久化播放历史中移除，打印 `Removed N history entries` 并以 0 退出（N 为实际移除的历史条目数）；未匹配曲库或不在历史中的路径 SHALL 静默跳过；累计播放统计 SHALL NOT 被修改。`--dry-run` 打印 `Would remove N history entries` 且不写入。空白路径或与其他一次性模式同用 SHALL 以 2 退出并输出可读错误；读写数据库失败时以 1 退出且不改动历史。

#### Scenario: 移除指定曲目的历史

- **WHEN** 播放历史含 a、b、c 且用户运行 `music-tui --remove-history /m/a.mp3 --remove-history /m/unknown.mp3`
- **THEN** 历史只剩 b、c 并打印 `Removed 1 history entries` 且退出 0，累计播放统计不变

#### Scenario: 干跑

- **WHEN** 用户运行 `--remove-history /m/a.mp3 --dry-run`
- **THEN** 打印 `Would remove 1 history entries` 且历史不变

#### Scenario: 参数错误

- **WHEN** 用户传入 `--remove-history ""` 或同时传入 `--remove-history /m/a.mp3` 与 `--clear-history`
- **THEN** 以 2 退出并输出可读错误
