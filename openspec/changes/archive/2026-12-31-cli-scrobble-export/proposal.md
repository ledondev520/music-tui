# Proposal: 导出播放历史为离线 scrobble 记录

## Why

播放历史（`play_history` 中每首曲目最近一次播放时间，最多 200 条）已有 `--history` 文本与 JSON 输出，但外部工具（Last.fm/ListenBrainz 的离线文件导入、个人收听统计脚本）普遍消费扁平的制表符分隔记录 `artist<TAB>title<TAB>album<TAB>played_at`。目前只能自行解析 JSON 并按时间重排。成熟音乐工具（mpdscribble、lastfmsubmitd）都提供 scrobble 导出。注意 `RecordPlayAt` 对同一曲目只保留最新一条，因此导出语义为“每曲最近一次播放”。

## What Changes

- 新增 `--scrobble-export`（文本）：读取播放历史并按播放时间从旧到新排序，每行 `艺术家<TAB>标题<TAB>专辑<TAB>播放时间（UTC RFC3339）`，最后打印 `<N> plays`；空历史只打印 `0 plays`，退出 0。
- 新增 `--scrobble-export-json`：JSON 数组（按时间升序），每项 `{artist, title, album, played_at}`（`played_at` 为 UTC RFC3339 或 null），空历史 `[]`。
- 两者只读，与其他一次性模式互斥（退出 2）；`--limit` / `--sort-by-field` 不适用（保持仅历史/最常播放）。
- 帮助（History & stats 组）与 README 更新。

## Capabilities

- `cli-launcher`: 新增 scrobble 导出命令行要求。

## Impact

- 受影响代码：`cmd/music-tui/main.go`、`cmd/music-tui/main_test.go`、`README.md`。

## Non-Goals

- 不发起网络提交（仅离线导出）。
- 不导出累计播放次数（那是 `--top-played`）。
