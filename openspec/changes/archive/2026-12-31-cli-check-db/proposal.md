# Proposal: 命令行检查数据库完整性

## Why

SQLite 数据库可能因断电、磁盘满或手工拷贝损坏；导入备份前 `--import-backup` 会校验，但日常运行无法主动检查当前库。SQLite 自带 `PRAGMA integrity_check` / `PRAGMA quick_check`，成熟工具（`sqlite3 PRAGMA`、`beets` 的 `beet check`）均暴露完整性检查。新增只读命令让用户与脚本能验证数据库文件健康并报告表行数摘要。

## What Changes

- 新增 `--check-db`（文本）：打开本地数据库后执行 `PRAGMA integrity_check`：结果为 `ok` 时打印 `Database OK` 并追加 `Tracks: N`、`Playlists: N`（不含收藏）、`History: N`、`Settings: N` 摘要行，退出 0；结果不是 `ok` 时逐行打印 `Corrupt: <消息>` 并退出 1。
- 新增 `--check-db-json`：输出 JSON 对象 `{ok: bool, messages: []string (空数组表示无问题), tracks, playlists, history, settings}`，损坏时退出码仍为 1（JSON 仍输出）。
- 在 `internal/store/db.go` 新增 `Store.IntegrityCheck() ([]string, error)`：执行 `PRAGMA integrity_check` 收集所有行（正常返回空切片或 `["ok"]` —— 统一归一化为 ok 时返回空切片）。
- 两者与其他一次性模式互斥（退出 2）；只读，不修改数据。

## Capabilities

- `cli-launcher`: 新增数据库完整性检查命令行要求。

## Impact

- 受影响代码：`internal/store/db.go`（新方法 + 测试）、`cmd/music-tui/main.go`、`cmd/music-tui/main_test.go`、`README.md`。

## Non-Goals

- 不做 `REINDEX` 或自动修复。
- 不校验备份文件（`--import-backup` 已有校验）。
