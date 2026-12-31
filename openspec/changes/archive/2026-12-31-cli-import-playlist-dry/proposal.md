# Proposal: 清理操作试运行扩展到歌单与队列变更

## Why

上一轮为六种清理模式加入了 `--dry-run`，但其他会改动歌单或队列的命令行操作（`--delete-playlist`、`--queue-remove`、`--queue-prune`、`--playlist-add` / `--playlist-remove`）仍无预览能力，用户在脚本里批量修改歌单前无法先确认影响数量。成熟 CLI 的试运行通常覆盖同类写操作。

## What Changes

- 扩展 `--dry-run` 可配合：`--delete-playlist <名称>`（打印 `Would delete playlist <名称> with N tracks`）、`--queue-remove <路径>…`（打印 `Would remove N tracks from the queue`）、`--queue-prune`（打印 `Would remove N missing tracks from the queue`）、`--playlist-add <名称> --track <路径>…`（打印 `Would add N tracks to <名称>`）、`--playlist-remove <名称> --track <路径>…`（打印 `Would remove N tracks from <名称>`）。全部不修改数据库。
- 计数口径与对应真实命令一致：队列移除按与真实操作相同的路径匹配计数；队列清理统计将移除的悬空 ID 数；歌单增减按实际会变更的条目计数（重复/不存在的路径不计）。
- 已存在的歌单不存在/空白等校验错误仍按原规则退出 1/2；`--dry-run` 未搭配任一受支持模式时退出 2 并列出全部可搭配模式。
- 帮助、README、测试更新。

## Capabilities

- `cli-launcher`: 补充清理类命令行试运行要求（扩展受支持模式集合与文案）。

## Impact

- 受影响代码：`cmd/music-tui/main.go`、`cmd/music-tui/main_test.go`、`README.md`、`openspec/specs/cli-launcher/spec.md`（由归档更新）。

## Non-Goals

- 不覆盖 `--import-backup`、`--import-queue`、`--import-playlist`、`--dedupe-*`、`--shuffle-*`、`--sort-playlist`、`--sync` 等更复杂操作。
- 不新增交互确认。
