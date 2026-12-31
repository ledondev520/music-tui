# Proposal: 队列增删清空命令行扩展

## Why

队列已可通过 `--queue` 追加、`--import-queue` 追加、`--clear-queue` 清空与 `--export-queue` 导出，但无法从命令行移除指定曲目或调整顺序；脚本无法做“先清队列再按顺序重建”以外的精细编辑。

## What Changes

- 新增 `--queue-remove <路径>`（可重复）：打开本地数据库后，把持久化队列中匹配这些路径（清理后路径与曲库路径一致比较）的曲目条目移除并保存，打印 `Removed N tracks from the queue` 后退出 0；未在队列中的路径静默跳过
- 新增 `--queue-prune`：移除持久化队列中已不在曲库的悬空 ID 并保存，打印 `Removed N missing tracks from the queue`；没有悬空 ID 时仍打印该摘要（N=0）且不改动队列。
- 两者与其他一次性模式（含 `--queue`、`--clear-queue`、`--queue-tracks`、`--queue-json`）互斥，冲突退出 2。

## Capabilities

- `cli-launcher`: 新增队列移除与清理悬空条目的命令行要求。

## Impact

- 受影响代码：`cmd/music-tui/main.go`（含帮助输出 Play queue 组）、`cmd/music-tui/main_test.go`、`README.md`。
