# Proposal: 新建歌单命令行

## Why

命令行已能重命名、删除、复制、合并、排序、去重歌单，但无法凭空新建一个空歌单；脚本需要先建空歌单再 `--playlist-add --track` 添加曲目，目前只能先写入一个空 M3U 再 `--import-playlist`，绕路且语义不清。

## What Changes

- 新增 `--create-playlist <名称>`：创建空歌单（重名自动追加 ` (2)`、` (3)`…，与复制/合并目标一致），打印 `Created playlist <实际名称>`。
- 空白名称或与其他一次性模式互斥时退出 2；`favorites` 为保留名（与重命名规则一致），不可用于创建。

## Capabilities

- `cli-launcher`: 新增新建歌单命令行模式。

## Impact

- 受影响代码：`cmd/music-tui/main.go`、`cmd/music-tui/main_test.go`、`README.md`。
- 复用 `Store.CreatePlaylist` / `uniquePlaylistName` 与 `lookupPlaylistForCLI` 的命名约定。

## Non-Goals

- 不提供 `--create-playlist` 同时添加曲目的选项（用 `--playlist-add` 组合）。
- 不改变 TUI 新建歌单行为。
