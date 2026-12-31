## ADDED Requirements

### Requirement: 同步与备份试运行

命令行 SHALL 允许 `--dry-run` 配合 `--sync`、`--export-backup` 与 `--import-backup`：`--sync --dry-run` 扫描音乐目录并与库内 mtime 比较，不解析音频、不改动数据库，打印 `Would sync: A added, U updated, R removed` 并退出 0；`--export-backup <路径> --dry-run` 校验目标可用后打印 `Would back up database to <路径>` 且不创建文件；`--import-backup <路径> --dry-run` 校验备份文件有效后打印 `Would restore database from <路径> (N tracks)` 且不替换数据库。无效目录、已存在的备份目标或损坏的备份文件仍以 1 退出并输出可读错误。

#### Scenario: 同步试运行

- **WHEN** 音乐目录有 1 个新文件，库内 1 条记录的文件已消失，用户运行 `--sync <目录> --dry-run`
- **THEN** 打印 `Would sync: 1 added, 0 updated, 1 removed` 且数据库内容不变

#### Scenario: 备份导出与恢复试运行

- **WHEN** 用户运行 `--export-backup /tmp/snap.db --dry-run`
- **THEN** 打印 `Would back up database to /tmp/snap.db` 且不创建文件
- **WHEN** 备份文件含 2 首曲目，用户运行 `--import-backup /tmp/snap.db --dry-run`
- **THEN** 打印 `Would restore database from /tmp/snap.db (2 tracks)` 且数据库文件不变
