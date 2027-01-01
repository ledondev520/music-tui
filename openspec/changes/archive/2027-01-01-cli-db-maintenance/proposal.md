# Proposal: cli-db-maintenance

## Why

命令行已经能检查数据库完整性（`--check-db` / `--check-db-json`）和导出/恢复备份，但长期使用后库内的孤儿记录（已删除曲目的 `playlist_tracks`、`play_history`、`track_stats`、`play_log` 行与 `lyrics_offset.*` 设置）只有同步/清理缺失文件路径才会顺带清除，且无法压缩 SQLite 文件空间。用户需要一个显式的维护入口，并且能先预览再执行。成熟工具（如 SQLite CLI、许多本地应用）提供 `PRAGMA optimize` / `VACUUM` 与孤儿清理。

## What Changes

- 新增只读 `--db-orphans` / `--db-orphans-json`：统计并列出库中的孤儿行（playlist_tracks、play_history、track_stats、play_log 中指向不存在曲目的行，以及 `lyrics_offset.*` 中指向不存在曲目的设置键）；文本输出逐类计数与汇总 `N orphan rows`，JSON 输出对象；无孤儿时输出 `No orphan rows`。
- 新增写模式 `--prune-orphans`：以事务删除上述孤儿行（复用与 `PruneMissing` 相同的 SQL），打印 `Removed N orphan rows`；支持 `--dry-run` 只打印 `Would remove N orphan rows`；无孤儿时打印 `No orphan rows` 并退出 0。
- 新增写模式 `--vacuum-db`：执行 `VACUUM` 压缩数据库文件，打印 `Vacuumed database`；支持 `--dry-run` 只预览 `Would vacuum database`；不修改任何数据行。
- 以上模式与其他一次性模式互斥（退出 2），`--dry-run` 仅允许写模式；帮助与 README 命令行表同步。

## Capabilities

- `cli-launcher`: 新增数据库维护命令行需求（孤儿统计、清理与压缩）。

## Impact

- 代码：`internal/store/db.go` 新增 `OrphanCounts` / `PruneOrphans` / `Vacuum`；`cmd/music-tui/cli_stats.go` 或 `cli_data.go` 新增运行函数；`cli_args.go` 标志、校验、互斥与 dry-run 白名单；`main.go` 分发；README 与 `main_test.go` 标志列表。
- 规格：`openspec/specs/cli-launcher/spec.md`。
- 不受影响：TUI、曲库同步路径（其 `PruneMissing` 行为不变）、备份恢复逻辑。

## Non-Goals

- 不在 TUI 中增加数据库维护入口。
- 不自动在启动时执行 VACUUM 或孤儿清理。
