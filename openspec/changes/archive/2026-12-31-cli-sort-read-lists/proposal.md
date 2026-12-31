# 搜索结果与歌单曲目列表支持 --sort-by

## Why
`--sort-by` 已用于 `--list-tracks[-json]`、`--sort-playlist`、`--sort-queue`，但只读的 `--search[-json]`（含 `--export-out`）与 `--playlist-tracks[-json]` 只能按曲库默认顺序或歌单原顺序输出，脚本想按标题 / 时长等字段查看匹配结果时无从下手。成熟 CLI 搜索工具（fd `--sort-by` 等）都把排序作为搜索输出的标准修饰旗标；复用共享排序字段集合保持命令行一致。

## What Changes
- `--search <查询>`、`--search-json <查询>`、`--search <查询> --export-out <路径>` 与 `--playlist-tracks <名称>`、`--playlist-tracks-json <名称>` 接受 `--sort-by <字段>`（`artist_album`、`title`、`album`、`year`、`duration`、`format`、`added`）：查询过滤后按共享曲库排序语义排序，再应用 `--limit`，文本行 / 摘要计数 / JSON 数组 / M3U 导出均为排序后的结果。
- `--sort-by` 校验允许 `--search`、`--search-json`、`--playlist-tracks`、`--playlist-tracks-json` 配对；未知字段或与不支持的模式（如 `--search-queue`、`--stats`）配对仍退出 2。

## Capabilities
- `cli-launcher`：新增「搜索结果与歌单曲目列表排序命令行」。

## Impact
- 代码：`cmd/music-tui/cli_library.go`、`cli_playlist.go`、`cli_args.go`、`main.go` 与测试。
- 文档：`README.md`、`CHANGELOG.md`。

## Non-Goals
- 不改变 `--search-queue` 的入队顺序，也不为 `--queue-tracks[-json]` 增加排序。
- 不新增旗标。
