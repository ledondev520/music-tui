# Proposal: 歌词偏移命令行管理

## Why

歌词时间偏移（`[` / `]`）只能在 TUI 中逐曲调整，脚本批量校准或查看当前偏移值没有命令行入口；维护数据库时也无法一次清除所有已保存的偏移。

## What Changes

- 新增命令行模式 `--lyrics-offset <路径> --offset-ms <毫秒>`：为曲库中该路径的曲目设置/覆盖歌词偏移（范围 ±30000 ms，超界夹紧），打印 `Set lyrics offset for <标题> to <±N.N>s`。
- 新增 `--clear-lyrics-offsets`：删除所有 `lyrics_offset.*` 设置（不触碰其他设置），打印 `Cleared N lyrics offsets`。
- 两模式互斥，也与其他一次性模式互斥；参数缺失或非整数毫秒退出 2。

## Capabilities

- `cli-launcher`: 新增歌词偏移命令行模式。

## Impact

- 受影响代码：`cmd/music-tui/main.go`、`cmd/music-tui/main_test.go`、`README.md`。
- 复用 `store.KeyLyricsOffsetPrefix` 与现有的毫秒持久化格式；新增存储方法 `ClearSettingsWithPrefix`。

## Non-Goals

- 不自动探测或推算偏移。
- 不改变 TUI 中的 `[` / `]` 行为。
