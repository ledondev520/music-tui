# Proposal: 队列移动与反转命令行

## Why

队列已可查看（`--queue-tracks` / `--queue-json`）、追加、移除与清理，但从命令行仍无法调整队列顺序：把一首曲目移到队首/队尾（下一首播放或压轴）只能先清空再重建。补上最小而稠密的顺序编辑能力。

## What Changes

- 新增 `--queue-move <路径>` 配合 `--to-index <n>`：把队列中匹配该路径（清理后路径与曲库一致比较）的第一个条目移动到 0 起始下标 `n`（越界夹紧到 `[0, len-1]`），打印 `Moved <标题> to position <n+1>`（1 起始）后退出 0；路径不在队列时打印 `Track not in queue` 并退出 1 且不修改队列。
- 新增 `--queue-reverse`：反转持久化队列顺序并打印 `Reversed N queued tracks`；队列少于 2 项时不变仍打印摘要。
- 两者与其他一次性模式互斥，冲突退出 2；帮助位于 Play queue 组。

## Capabilities

- `cli-launcher`: 新增队列移动与反转命令行要求。

## Impact

- 受影响代码：`cmd/music-tui/main.go`、`cmd/music-tui/main_test.go`、`README.md`。

## Non-Goals

- 不提供任意排序（用 `--import-queue` 按 M3U 顺序重建）。
- 不改变 TUI 队列排序/移动行为。
