# Proposal: 清空运行时状态的命令行

## Why

TUI 中已能清空播放队列（`C`）、最近播放历史（`C`）与播放统计（`C`），但命令行缺少对应的一键操作，脚本或维护场景无法重置这些会话状态，只能手工编辑数据库。

## What Changes

- 新增一次性 CLI 模式：`--clear-queue`、`--clear-history`、`--clear-stats`。
- 清空队列只清除持久化的 `queue_ids` 设置；清空历史只删除 `play_history`；清空统计只删除 `track_stats`。三者互不干扰，也不改动曲库、歌单与其他设置。
- 每个模式打印一行汇总（`Cleared N queued tracks` / `Cleared N history entries` / `Cleared N play stats`），空状态打印 0。
- 新增 flag 与其他一次性模式互斥；任意组合两个清空模式同样报错并退出 2。

## Capabilities

- `cli-launcher`: 新增清空命令行模式。

## Impact

- 受影响代码：`cmd/music-tui/main.go`、`README.md`、`cmd/music-tui/main_test.go`。
- 复用现有存储方法：`ClearHistory`、`ClearPlayStats` 与 `KeyQueueIDs` 设置。

## Non-Goals

- 不提供撤销；命令行清空为显式一次性操作。
- 不修改 TUI 行为与按键。
