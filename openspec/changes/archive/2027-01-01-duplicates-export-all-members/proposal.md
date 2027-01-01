# Proposal: duplicates-export-all-members

## Why

重复曲目报告浮层的 `w` 只导出每组的「最佳格式」成员（`Duplicates.m3u`），适合作为清理后的保留清单；但用户在清理重复文件前需要一份包含**全部重复成员**的清单来核对或批量处理，命令行 `--duplicate-report-m3u` 同样只导出最佳成员。成熟工具通常同时提供「保留清单」与「待清理清单」。

## What Changes

- `store` 或 `library` 层新增 `DuplicateGroup.Members()` 约定无需新增方法；`library` 新增 `DuplicateMembers(groups []DuplicateGroup, bestOnly bool)` 或在 TUI 侧实现 `duplicatesMemberTracks()`：按显示顺序展开当前显示的重复组（过滤生效时只含匹配组），每组内按成员原有顺序列出全部成员。
- 监听 `library.duplicate_report` 作用域新增 `w` 之外的 `X`？——现有 `x` 未被重复曲目浮层占用（各浮层用 `x` 移除，此处无条目可移除）；选择 `W` 与收听统计 `W`（艺术家导出）保持一致：在重复曲目浮层绑定 `duplicates.export_all_m3u` 到 `W`，写出 `<数据目录>/exports/Duplicates all.m3u`，状态栏 `Exported to <路径>`。
- 命令行新增修饰旗标 `--duplicate-report-m3u-all <路径>`（与 `--duplicate-report[-json]` 同用，遵守 `--query`、`--limit`、`--absolute`、`--csv`、`--dry-run`）：写出当前显示的重复组全部成员（组内保持报告成员顺序），与 `--duplicate-report-m3u` 互斥。
- `--csv` 与 `--absolute` 允许列表、帮助文本、README 与测试同步。

## Capabilities

- `keybinding-system`：新增「重复曲目报告导出全部成员键位」需求。
- `cli-launcher`：新增「重复曲目报告全部成员 M3U 导出」需求。

## Non-Goals

- 不改变 `duplicates.export_m3u`（最佳成员）与 `--duplicate-report-m3u` 的行为。
- 不提供逐个成员的单独导出。

## Impact

- `internal/tui/duplicates.go`、`internal/tui/keymap.go`、`internal/tui/i18n.go`、`cmd/music-tui/cli_stats.go`、`cmd/music-tui/cli_args.go`、`cmd/music-tui/main.go`、README、测试与规格。
