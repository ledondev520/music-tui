# Proposal: 数据库备份与恢复命令行

## Why

曲库、歌单、历史与统计都保存在单个 SQLite 文件中，没有内置备份入口。用户手工复制数据库文件时数据库可能正被打开（WAL 模式下可能丢失未合并的日志），恢复时也缺少校验，容易把损坏文件写进主库。

## What Changes

- 新增 `--export-backup <路径>`：用 SQLite `VACUUM INTO` 把当前数据库一致地导出到目标文件（目标已存在则报错不改写），打印 `Backed up database to <路径>`。
- 新增 `--import-backup <路径>`：校验来源文件是含 `tracks` / `playlists` / `settings` 表的 SQLite 数据库后，整体替换主数据库（覆盖当前库），打印 `Restored database from <路径> (<N> tracks)`。
- 两模式互斥，也与其他一次性模式互斥；空路径或缺失参数退出 2；来源无效退出 1 且不改动现有数据库。

## Capabilities

- `cli-launcher`: 新增备份与恢复命令行模式。

## Impact

- 受影响代码：`cmd/music-tui/main.go`、`internal/store/db.go`（新增 `VacuumInto`、`CheckBackupFile`、`ReplaceDatabase`）、`cmd/music-tui/main_test.go`、`internal/store` 测试、`README.md`。
- 恢复在主数据库连接关闭后执行（文件级替换），并清理 `-wal` / `-shm` 伴生文件。

## Non-Goals

- 不做增量备份或定时备份。
- 不跨版本迁移备份文件（旧库打开时由现有迁移负责升级）。
