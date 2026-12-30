# Proposal: cli-stats-export-queue

## Why

命令行已有导出/导入/列歌单/预置队列/搜索等一次性模式，但缺少两类脚本常用能力：（1）查看曲库概况（成熟音乐库工具如 beets 的 `beet stats`、cmus 的状态输出）——曲目数、总时长、各格式分布、歌单数与播放历史条数，便于验证同步结果与排查存储；（2）把当前持久化播放队列导出为 M3U 文件备份/分享（配合已有 `--queue <path>` 与 `--search-queue <query>` 形成「预置队列 → 导出备份」闭环）。

## What Changes

- 新增 `--stats` 一次性模式：打开数据库后向标准输出打印多行统计：`Tracks: N`、`Total duration: H:MM:SS`、`Formats: <FORMAT> N[, ...]`（按格式字母序）、`Playlists: N`（不含内置收藏）、`Play history entries: N`，退出 0；不启动 TUI、不初始化音频。
- 新增 `--export-queue <路径>`：把持久化播放队列 `queue_ids` 中仍在曲库的曲目按队列顺序（跳过已删除/缺失曲目）写出扩展 M3U 文件（复用 `library.WriteM3U`，原子写），向标准输出打印 `Exported N tracks to <path>` 并退出 0；空队列也写出仅含 `#EXTM3U` 头的文件并退出 0；写失败、缺少路径参数或与其它一次性模式冲突时向标准错误输出可读错误退出非 0。
- 规格：`cli-launcher` 新增两个 ADDED 需求（含场景）；README 功能表与帮助文本更新。

## Capabilities

- `cli-launcher`

## Impact

- `cmd/music-tui/main.go`（flag、help、`runStats`、`runExportQueue`）、`cmd/music-tui/main_test.go`、`README.md`。
