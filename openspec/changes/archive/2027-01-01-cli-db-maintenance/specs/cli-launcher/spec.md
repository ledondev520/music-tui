## ADDED Requirements

### Requirement: 孤儿记录统计命令行

命令行 SHALL 支持只读 `--db-orphans` 与 `--db-orphans-json`：统计指向不存在曲目的孤儿记录（playlist_tracks、play_history、track_stats、play_log 行及 lyrics_offset.* 设置键）。文本输出逐类计数与汇总 `N orphan rows`，无孤儿时打印 `No orphan rows`；JSON 输出包含五类计数与总数字段的对象。统计模式 SHALL NOT 修改数据库。

#### Scenario: 统计孤儿记录

- **WHEN** 数据库含 2 条指向已删除曲目的历史行与 1 条孤儿歌词偏移设置，用户运行 `--db-orphans`
- **THEN** 输出包含各计数与汇总 `3 orphan rows`，数据库内容不变

#### Scenario: 无孤儿

- **WHEN** 数据库没有孤儿记录且用户运行 `--db-orphans`
- **THEN** 输出 `No orphan rows` 并退出 0

### Requirement: 孤儿记录清理命令行

命令行 SHALL 支持 `--prune-orphans`：在一个事务内删除全部孤儿记录并打印 `Removed N orphan rows`，无孤儿时打印 `No orphan rows`；`--dry-run` SHALL 只打印 `Would remove N orphan rows` 且不写入。清理 SHALL NOT 删除曲目、歌单、设置或历史中仍有效的记录。

#### Scenario: 清理孤儿记录

- **WHEN** 数据库含 2 条孤儿历史行与 1 条孤儿歌词偏移设置，用户运行 `--prune-orphans`
- **THEN** 删除这 3 条孤儿记录并输出 `Removed 3 orphan rows`，其余数据不变
- **AND** 再次运行 `--prune-orphans` 输出 `No orphan rows`

#### Scenario: 预览孤儿清理

- **WHEN** 存在孤儿记录且用户运行 `--prune-orphans --dry-run`
- **THEN** 输出 `Would remove N orphan rows` 且孤儿记录保持不变

### Requirement: 数据库压缩命令行

命令行 SHALL 支持 `--vacuum-db` 执行 SQLite `VACUUM` 压缩数据库文件并打印 `Vacuumed database`；`--dry-run` SHALL 只打印 `Would vacuum database` 且不修改文件。以上数据库维护模式彼此互斥并与其他一次性模式互斥（退出 2）。

#### Scenario: 压缩数据库

- **WHEN** 用户运行 `--vacuum-db`
- **THEN** 数据库文件被压缩且输出 `Vacuumed database`
- **WHEN** 用户运行 `--vacuum-db --dry-run`
- **THEN** 只输出 `Would vacuum database` 且不修改文件

#### Scenario: 模式互斥

- **WHEN** 用户同时传入 `--vacuum-db --db-orphans` 或 `--prune-orphans --stats`
- **THEN** 命令以 2 退出并输出可读错误
