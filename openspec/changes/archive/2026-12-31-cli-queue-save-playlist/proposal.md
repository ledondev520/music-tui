# Proposal: 队列保存为歌单命令行

## Why

TUI 队列浮层中 `s` 可以把当前队列保存为歌单，但命令行没有对应入口；脚本或自动化流程在预置队列（`--queue` / `--import-queue` / `--search-queue`）之后无法一键落盘为歌单。

## What Changes

- 新增 `--save-queue-playlist [名称]`：默认名称与 TUI 一致（`Queue`），把持久化队列中仍存在于曲库的曲目按队列顺序保存为新歌单，重名自动追加 ` (2)`、` (3)`…；打印 `Saved N tracks to <名称>`。
- 队列为空时仍创建空歌单（与 `--import-playlist` 行为一致）并打印 `Saved 0 tracks to <名称>`。
- 空白名称使用默认 `Queue`；与其他一次性模式互斥时退出 2。

## Capabilities

- `cli-launcher`: 新增队列保存为歌单命令行模式。

## Impact

- 受影响代码：`cmd/music-tui/main.go`、`cmd/music-tui/main_test.go`、`README.md`。
- 复用 `parseQueueIDs` 与 `Store.CreatePlaylistFromTrackIDs`。

## Non-Goals

- 不提供保存队列过滤子集的选项（命令行无过滤态）。
- 不修改队列本身。
