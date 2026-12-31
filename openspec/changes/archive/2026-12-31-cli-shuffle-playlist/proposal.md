# Proposal: 歌单随机重排命令行

## Why

TUI 歌单曲目层已支持 `S` 随机重排并持久化（`Store.ShufflePlaylist`），但命令行只有 `--sort-playlist` 排序，没有等价的随机重排入口；批处理/脚本无法随机化歌单顺序。

## What Changes

- 新增 `--shuffle-playlist <名称>`：打开本地数据库后按名称查找歌单（`favorites` 不区分大小写），用 `Store.ShufflePlaylist`（Fisher-Yates，保持曲目集合不变、位置连续）重排该歌单并持久化，打印 `Shuffled N tracks in <名称>` 后退出 0；歌单为空或仅一首曲目时行为为空操作，仍打印 `Shuffled N tracks in <名称>`。
- 名称为空白或与其他一次性模式同时提供 SHALL 退出 2；歌单不存在或读写失败时输出可读错误并退出 1 且不修改歌单。

## Capabilities

- `cli-launcher`: 新增歌单随机重排命令行要求。

## Impact

- 受影响代码：`cmd/music-tui/main.go`、`cmd/music-tui/main_test.go`、`README.md`。

## Non-Goals

- 不支持指定随机种子（与 TUI 行为一致）。
- 不改变 `--sort-playlist` / `--dedupe-playlist`。
