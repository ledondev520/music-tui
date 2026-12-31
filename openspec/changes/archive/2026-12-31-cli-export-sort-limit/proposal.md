# 导出模式支持 --sort-by 与 --limit

## Why
列表与搜索导出已支持 `--sort-by` / `--limit`，但 `--export-playlist`（含 `--query` 过滤）与 `--export-queue` 只能按歌单原顺序 / 队列原顺序写出整份 M3U，想导出「按标题排序的前 20 首」或「最近添加的 10 首」仍需先导出再手工处理。成熟 CLI（mpdscribble/m3u 工具链、fd/rg 的 `--sort` + `--limit` 组合）对导出同样接受排序与截断修饰。

## What Changes
- `--export-playlist <名称>`（含 `--export-out`、`--query`、`--absolute`）接受 `--sort-by <字段>` 与 `--limit <N>`：先按查询过滤，再按共享曲库排序语义排序，最后截断，`Exported N tracks to <路径>` 的 N 为最终写出条数。
- `--export-queue <路径>` 接受 `--sort-by <字段>` 与 `--limit <N>`：排序只重排仍在曲库的条目（缺失条目保持槽位，与 `--sort-queue` / `--queue-tracks` 一致），M3U 只写出仍在曲库的条目；截断作用于最终写出条数。
- `--sort-by` 与 `--limit` 校验允许上述两种导出模式配对；未知字段或不支持的配对仍以 2 退出。

## Capabilities
- `cli-launcher`：新增「导出排序与截断命令行」。

## Impact
- 代码：`cmd/music-tui/cli_playlist.go`、`cli_queue.go`、`cli_args.go`、`main.go` 与测试。
- 文档：`README.md`、`CHANGELOG.md`。

## Non-Goals
- 不改变 `--export-all-playlists` 与 `--export-backup` 的行为，不新增旗标。
