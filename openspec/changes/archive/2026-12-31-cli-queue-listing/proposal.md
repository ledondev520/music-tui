# Proposal: 队列查看命令行

## Why

持久化播放队列只能通过 `--export-queue <路径>` 写成 M3U 文件才能查看，脚本/用户无法直接从命令行查看队列当前内容（顺序、曲目、缺失条目）。歌单与历史已有文本与 JSON 两种列表命令，队列缺少对应的只读查看入口。

## What Changes

- 新增 `--queue-tracks`：按队列顺序为每首仍在曲库中的曲目打印 `艺术家<TAB>标题<TAB>路径`（艺术家为空回退专辑艺术家），缺失曲目跳过，最后打印 `<N> tracks`；空队列只打印 `0 tracks`。
- 新增 `--queue-json`：按队列顺序输出 JSON 数组（空队列 `[]`，与其他 `-json` 命令一致）；曲库中存在的条目含 `id`、`artist`、`title`、`path`、`duration_ms`、`format` 与 `missing: false`；已不在曲库的 ID 保留为只含 `id` 与 `missing: true` 的对象（其余字段省略）。
- 两者与其他一次性模式（含 `--export-queue`、`--queue`）互斥，冲突退出 2。

## Capabilities

- `cli-launcher`: 新增队列查看文本与 JSON 命令。

## Impact

- 受影响代码：`cmd/music-tui/main.go`、`cmd/music-tui/main_test.go`、`README.md`。
- 复用 `parseQueueIDs`、`Store.AllTracks` 与现有 JSON 辅助（`cliTrackArtist`、`jsonTrackFormat`）。

## Non-Goals

- 不修改队列（增删用 `--queue` / `--clear-queue` / `--import-queue`）。
- 不改变 `--export-queue` 行为。
