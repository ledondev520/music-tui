# Proposal: 歌单去重命令行

## Why

歌单经多次合并、导入后常出现同一首歌的重复条目（同一曲目以不同格式/路径同时入库，例如 MP3 与 FLAC 版本都进入歌单；`playlist_tracks` 主键保证同一 track ID 不会重复）。TUI 与命令行已有排序、合并、复制，但没有按歌曲去重的入口。

## What Changes

- 新增 `--dedupe-playlist <名称>`：按与「无损优先」相同的歌曲身份（小写 艺术家 · 专辑 · 标题）去重，每个身份保留音质最高的一条（音质相同保留先出现者），写回歌单；打印 `Deduplicated <name>: removed N tracks`（无重复时打印 removed 0 且不写库）。
- 支持 `favorites` 作为名称。
- 空白名称或与其他一次性模式互斥时退出 2；找不到歌单退出 1。

## Capabilities

- `cli-launcher`: 新增歌单去重命令行模式。

## Impact

- 受影响代码：`cmd/music-tui/main.go`、`cmd/music-tui/main_test.go`、`README.md`。
- 复用 `lookupPlaylistForCLI`、`GetPlaylistTracks` 与 `Store.ReorderPlaylist`。

## Non-Goals

- 不做模糊匹配去重（仅按规范化后的 艺术家/专辑/标题 精确相等）。
- 不修改其他歌单。
