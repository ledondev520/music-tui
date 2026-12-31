# Design: 数据库备份与恢复命令行

## 备份

`Store.VacuumInto(dst)` 执行 `VACUUM INTO ?`（SQLite 3.27+ 内置，Go 驱动自带版本满足要求）。目标路径先检查不存在，避免覆盖用户文件；父目录不存在时自动创建。`VACUUM INTO` 生成一致快照，包含 WAL 中未合并的已提交事务。

## 校验与恢复

`CheckBackupFile(path)` 以只读方式用 `database/sql` 打开，查询 `sqlite_master` 确认存在 `tracks`、`playlists`、`settings` 三张表；无效或损坏时返回错误。`ReplaceDatabase(dbPath, backupPath)` 先用 `VACUUM INTO` 把备份文件写到主库同目录的临时文件（规范化页大小与 WAL 状态），再原子 `os.Rename` 覆盖主库并删除旧的 `dbPath-wal` / `dbPath-shm`。

CLI 在打开主库之前完成参数校验；`--import-backup` 模式不打开主库连接（或先关闭），校验通过后替换。

## 取舍

- 用 SQLite 自身的 `VACUUM INTO` 而不是复制文件：在 WAL 模式下保证一致性，导出的库为紧凑单文件。
- 恢复不自动重启进程；命令完成即退出，下次启动即使用恢复后的数据。
