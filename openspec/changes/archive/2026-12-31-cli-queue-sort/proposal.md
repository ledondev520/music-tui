# Proposal: 命令行队列排序

## Why

TUI 队列浮层的 `queue.sort` 支持按与本地曲库相同的字段循环排序（艺术家/专辑、标题、专辑、年份、时长、格式、最近添加），而命令行只有 `--queue-move` / `--queue-reverse` 手工调整顺序，缺少与 TUI 等价的按字段排序。脚本或用户整理持久化队列时无法复现 TUI 的排序结果。

## What Changes

- 新增 `--sort-queue` 布尔模式配合 `--sort-by <字段>`（复用歌单排序的字段集合与比较语义：`artist_album`、`title`、`album`、`year`、`duration`、`format`、`added`）：把持久化队列中仍存在于曲库的条目按字段稳定排序并写回，缺失曲目的条目保持在原索引位置不变（与 TUI `queue.sort` 相同），打印 `Sorted N queued tracks`（N 为仍在曲库中的条目数）；队列条目不超过 1 项时不修改数据且打印 `Sorted 0 queued tracks` / `Sorted 1 queued tracks`。
- `--sort-by` 当前只服务 `--sort-playlist`；扩展为也可配合 `--sort-queue`：两者必须成对出现，只出现 `--sort-queue` 或只出现 `--sort-by` 仍按参数错误退出 2；`--sort-playlist` 与 `--sort-queue` 互斥。
- 帮助（Play queue 组列出 `--sort-queue`，`--sort-by` 说明补充）；README 命令行表与测试更新。

## Capabilities

- `cli-launcher`: 新增队列排序命令行要求。

## Impact

- 受影响代码：`cmd/music-tui/main.go`、`cmd/music-tui/main_test.go`、`README.md`。
- 排序比较逻辑需与 TUI 本地曲库排序一致；现有 `runSortPlaylist` 使用的 store 排序函数可复用或抽象出共用比较器。

## Non-Goals

- 不支持升序 / 降序切换。
- 不改变队列中的缺失条目位置。
