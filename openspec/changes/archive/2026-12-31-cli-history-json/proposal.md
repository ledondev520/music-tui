# Proposal: 最近播放与最常播放 JSON 输出

## Why

`--history` 与 `--top-played` 目前只输出制表符文本，脚本难以可靠解析标题中的空白，也拿不到精确的播放时间戳、时长、格式与路径对齐后的结构化字段。已有 `--stats-json` 与 `--list-playlists-json` 先例，为播放历史类命令补齐一致的 JSON 输出。

## What Changes

- 新增 `--history-json`：按 `--history` 相同顺序（最新在前）输出 JSON 数组，每项含 `id`、`artist`、`title`、`path`、`duration_ms`、`format`、`played_at`（RFC3339，未知为 `null`）；空历史输出 `[]`。
- 新增 `--top-played-json`：按 `--top-played` 相同顺序（次数降序）输出 JSON 数组，每项含 `id`、`artist`、`title`、`path`、`duration_ms`、`format`、`play_count`、`last_played_at`（RFC3339 或 `null`）；无统计输出 `[]`。
- 两者与其他一次性模式（含 `--history` / `--top-played` 及 `--export-out` 组合）互斥，冲突时退出 2。

## Capabilities

- `cli-launcher`: 新增最近播放与最常播放 JSON 输出要求。

## Impact

- 受影响代码：`cmd/music-tui/main.go`、`cmd/music-tui/main_test.go`、`README.md`。
- 复用 `Store.RecentTrackEntries` 与 `Store.TopPlayedTracks`（`limit <= 0` 时分别使用内置上限）。

## Non-Goals

- 不改变 `--history` / `--top-played` 文本输出格式。
- 不新增导出为其他格式（仍用 `--export-out` 导出 M3U）。
