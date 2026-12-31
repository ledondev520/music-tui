# Tasks

## 1. 存储

- [x] 1.1 `internal/store/db.go`：`DBPath` 访问、`VacuumInto`、`CheckBackupFile`、`ReplaceDatabase`。
- [x] 1.2 `internal/store` 新增备份/恢复测试（含无效文件、目标已存在）。

## 2. CLI

- [x] 2.1 `cmd/music-tui/main.go`：两个 flag、校验、`runExportBackup` / `runImportBackup`、帮助文本、分发（恢复在打开主库前处理）。
- [x] 2.2 `cmd/music-tui/main_test.go`：解析、互斥、往返恢复行为。
- [x] 2.3 `README.md`：功能表补充命令行说明。

## 3. 验证

- [x] 3.1 全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
