# Proposal: 命令行按搜索结果批量增减歌单曲目

## Why

命令行已有 `--playlist-add <名称> --track <路径>…` 逐个添加路径，但用户想把“搜索到的 20 首歌”加入歌单时，必须先从 `--search` 输出剪切路径再拼接 `--track`，脚本繁琐。TUI 支持在搜索过滤结果上一键加入歌单（`a`）。新增基于与 `--search` 相同查询语义的批量命令，与 `--search-queue`（按查询加入队列）对称。

## What Changes

- 新增 `--playlist-add-search <名称>` 配合可重复的 `--search-query <查询>`（或复用已有查询旗标？——复用 `--search` 会与模式语义冲突）：定义新旗标 `--playlist-add-search <歌单>` 与 `--query <查询>`：按与 `--search` 相同的搜索语义匹配曲库，把匹配曲目按库默认顺序追加到指定歌单（跳过已在歌单中的曲目），打印 `Added N tracks to <名称>`。
- 新增 `--playlist-remove-search <歌单>` 与同样的 `--query <查询>`：从指定歌单移除匹配的曲目，打印 `Removed N tracks from <名称>`。
- `--query` 必须与两个新模式的恰好一个搭配；空查询、单独出现、与两个同时出现、与其他一次性模式同用退出 2；歌单不存在退出 1；`favorites` 不区分大小写，显示名 `Favorites`。
- 帮助（Playlists 组）与 README 更新。

## Capabilities

- `cli-launcher`: 新增按查询向歌单批量增删曲目的命令行要求。

## Impact

- 受影响代码：`cmd/music-tui/main.go`、`cmd/music-tui/main_test.go`、`README.md`。

## Non-Goals

- 不支持排序选项或过滤格式偏好（查询语义已覆盖 `f:` 前缀）。
- 不修改 `--playlist-add` / `--playlist-remove` 的既有行为。
