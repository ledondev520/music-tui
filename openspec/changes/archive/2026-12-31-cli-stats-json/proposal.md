# Proposal: 曲库统计 JSON 输出

## Why

`--stats` 目前只输出人类可读文本，脚本无法稳定解析曲目数、总时长、格式分布等字段。成熟 CLI 通常为机器使用提供 JSON 输出选项；本次为统计命令增加 `--stats-json` 一次性模式，输出结构化数据。

## What Changes

- 新增 `--stats-json`：以单个 JSON 对象打印曲库统计：`tracks`（曲目数）、`total_duration_ms`（总时长毫秒）、`formats`（格式 → 数量映射，按格式名排序）、`playlists`（不含内置收藏的歌单数）、`history_entries`（播放历史条目数）、`total_size_bytes`（曲目文件大小合计）。
- 与 `--stats` 互斥；与其他一次性模式互斥；无参数错误。

## Capabilities

- `cli-launcher`: 新增统计 JSON 输出模式。

## Impact

- 受影响代码：`cmd/music-tui/main.go`、`cmd/music-tui/main_test.go`、`README.md`。
- 复用 `AllTracks`、`GetPlaylists`、`HistoryCount` 与 `encoding/json`。

## Non-Goals

- 不把其他命令改为 JSON 输出（后续可逐个迁移）。
- 不提供 schema 版本字段。
