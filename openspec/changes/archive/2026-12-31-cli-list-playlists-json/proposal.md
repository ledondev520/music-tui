# Proposal: 歌单列表 JSON 输出

## Why

`--list-playlists` 输出制表符文本，脚本解析脆弱且不含曲目数以外的信息（如总时长）。已有 `--stats-json` 先例，为歌单列表补充 `--list-playlists-json` 一致的结构化输出。

## What Changes

- 新增 `--list-playlists-json`：输出 JSON 数组，每项含 `name`、`tracks`（曲库内曲目数）、`duration_ms`（曲目总时长毫秒）、`favorites`（是否内置收藏），顺序与 `--list-playlists` 一致。
- 与 `--list-playlists` 及其他一次性模式互斥（退出 2）。

## Capabilities

- `cli-launcher`: 新增歌单列表 JSON 输出。

## Impact

- 受影响代码：`cmd/music-tui/main.go`、`cmd/music-tui/main_test.go`、`README.md`。
- 复用 `Store.GetPlaylists`（已聚合 `TrackCount` 与 `TotalDuration`）。

## Non-Goals

- 不输出歌单曲目明细（用 `--playlist-tracks`）。
- 不提供改名等写操作。
