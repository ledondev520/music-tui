# Proposal: 单曲信息命令行

## Why

TUI 的曲目信息浮层（`i`）展示格式、时长、大小、音频属性、添加时间、播放统计与歌词偏移，但命令行只能靠 `--search` / `--playlist-tracks` 拿基础三列，脚本排查某文件为何未入库或查看统计需要多条命令拼装。

## What Changes

- 新增 `--track-info <路径>`：在曲库中按清理后路径查找曲目，打印该曲目的全部元数据（与曲目信息浮层同一数据源）：标题、艺术家、专辑艺术家、专辑、年份、曲目编号、流派、格式、时长（`mm:ss` 或 `h:mm:ss`）、文件大小（与 TUI 同格式）、音频属性（`44.1 kHz · Stereo · 16-bit`）、路径、ID、添加时间（未知为空）、播放次数与最近播放时间（未知为空）。
- 新增 `--track-info-json <路径>`：输出单个 JSON 对象，字段 `id`、`artist`、`album_artist`、`title`、`album`、`year`、`track_number`、`genre`、`path`、`format`、`duration_ms`、`size_bytes`、`sample_rate`、`channels`、`bits_per_sample`、`added_at`、`play_count`、`last_played_at`（时间 RFC3339 或 `null`）。
- 路径不在曲库时输出可读错误并退出 1；与所有其他一次性模式互斥，冲突退出 2。

## Capabilities

- `cli-launcher`: 新增单曲信息文本与 JSON 命令行要求。

## Impact

- 受影响代码：`cmd/music-tui/main.go`（含帮助 Library 组）、`cmd/music-tui/main_test.go`、`README.md`。
- 复用 `Store.AllTracks`、`formatFileSize`/`formatAudioInfo` 需移到 `library` 或复制纯函数；为保持单一来源，将格式化辅助抽到 `internal/library/display.go` 并让 TUI 调用。

## Non-Goals

- 不查询未入库文件的标签（只查曲库）。
- 不输出歌词正文。
