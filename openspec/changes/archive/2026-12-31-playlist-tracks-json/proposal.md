# Proposal: 歌单曲目 JSON 输出

## Why

`--playlist-tracks <名称>` 只输出制表符文本与 `N tracks` 汇总行，标题含制表符或换行时难以解析，脚本也拿不到时长、格式与稳定 ID。已有 `--list-playlists-json` / `--stats-json` / `--history-json` 先例，为歌单曲目列表补齐一致的结构化输出，方便管道与第三方工具消费。

## What Changes

- 新增 `--playlist-tracks-json <名称>`：按 `--playlist-tracks` 相同顺序输出 JSON 数组（空歌单为 `[]`），每项含 `id`、`artist`（清除控制字符、回退专辑艺术家）、`title`、`path`、`duration_ms`、`format`（未知为 `Unknown`）。
- 名称 `favorites` 不区分大小写对应内置收藏歌单；名称为空白、歌单不存在时输出可读错误并退出 1。
- 与其他一次性模式（含 `--playlist-tracks` 与 `--export-out` 组合）互斥，冲突退出 2。

## Capabilities

- `cli-launcher`: 新增歌单曲目 JSON 输出要求。

## Impact

- 受影响代码：`cmd/music-tui/main.go`、`cmd/music-tui/main_test.go`、`README.md`。
- 复用 `lookupPlaylistForCLI`、`Store.GetPlaylistTracks` 及现有 `jsonTrackFormat` 辅助。

## Non-Goals

- 不改变 `--playlist-tracks` 文本输出格式。
- 不输出收藏状态或播放统计（用 `--history-json` / `--top-played-json`）。
