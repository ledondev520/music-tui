## ADDED Requirements

### Requirement: 数据库备份恢复命令行

命令行 SHALL 支持 `--export-backup <路径>`：把当前数据库一致地导出到目标路径，目标已存在时不覆盖并退出 1，成功后打印 `Backed up database to <路径>`。命令行 SHALL 支持 `--import-backup <路径>`：校验来源为包含 tracks、playlists、settings 表的 SQLite 数据库后整体替换主数据库并打印 `Restored database from <路径> (<N> tracks)`；来源缺失、损坏或结构不符时退出 1 且不改动现有数据库。两模式互斥并与其他一次性模式互斥（退出 2）。

#### Scenario: 导出备份

- **WHEN** 曲库含 3 首曲目且用户运行 `--export-backup /tmp/backup.db`（目标不存在）
- **THEN** 生成可打开的 SQLite 文件并输出 `Backed up database to /tmp/backup.db`
- **AND** 备份文件包含全部曲目与歌单

#### Scenario: 目标已存在不覆盖

- **WHEN** 目标路径已有文件时运行 `--export-backup`
- **THEN** 命令退出 1 并输出可读错误
- **AND** 目标文件内容不变

#### Scenario: 恢复备份

- **WHEN** 备份文件含 3 首曲目且主库为空时运行 `--import-backup <路径>`
- **THEN** 主库恢复为 3 首曲目并输出 `Restored database from <路径> (3 tracks)`

#### Scenario: 无效备份

- **WHEN** 来源文件不存在或不是 SQLite 数据库
- **THEN** 命令退出 1 并输出可读错误
- **AND** 主库内容保持不变
