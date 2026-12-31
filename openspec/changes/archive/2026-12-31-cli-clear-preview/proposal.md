# Proposal: 清理类命令行选项试运行

## Why

`--clear-queue`、`--clear-history`、`--clear-stats`、`--clear-lyrics-offsets`、`--clear-lyrics-cache`、`--unset-setting <键>…` 会立即删除持久化数据，无确认也无预览。成熟 CLI（如 `rm --dry-run`、`git clean -n`、`apt --simulate`）为破坏性操作提供试运行，让用户与脚本在真正删除前确认影响范围。目前只能通过多个读取命令拼凑结果，且计数口径不完全一致。

## What Changes

- 新增 `--dry-run` 旗标：仅配合上述六种清理模式使用，不修改任何数据，只打印与真实运行相同的摘要并附带说明。
- `--clear-queue --dry-run` 打印 `Would clear N queued tracks`（N 为持久化队列条目数，含悬空 ID）；
- `--clear-history --dry-run` 打印 `Would clear N history entries`；
- `--clear-stats --dry-run` 打印 `Would clear N play stats`（有播放次数的曲目数）；
- `--clear-lyrics-offsets --dry-run` 打印 `Would clear N lyrics offsets`；
- `--clear-lyrics-cache --dry-run` 打印 `Would clear N lyrics cache entries`（按与真实清理相同口径统计 `*.json`，不计临时文件）；
- `--unset-setting <键>… --dry-run` 打印 `Would remove N settings`（仅统计当前存在的键，重复与不存在的键不计）。
- 不提供 `--dry-run` 的清理模式行为不变；`--dry-run` 单独出现或与其他一次性模式同用时退出 2。
- 帮助、README、测试更新。

## Capabilities

- `cli-launcher`: 新增清理类命令行试运行要求。

## Impact

- 受影响代码：`cmd/music-tui/main.go`、`cmd/music-tui/main_test.go`、`README.md`。
- 为统计 `--clear-lyrics-cache --dry-run` 的条目数，`internal/lyrics/cache.go` 新增只读计数方法（不删除文件）。

## Non-Goals

- 不新增交互式确认提示。
- 不支持其他破坏性操作（`--delete-playlist`、`--import-backup`、`--queue-prune` 等）的试运行。
