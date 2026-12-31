# 队列入队与创建歌单的 --sort-by / --limit

## Why
`--search`、`--playlist-tracks`、`--export-queue` 等只读模式已支持 `--sort-by` 与 `--limit`，但把匹配曲目写入队列或新歌单的一次性模式（`--search-queue`、`--queue-playlist`、`--queue-playlist-next`、`--create-playlist --query`）仍按默认顺序全量入队/建单；用户想要“按标题排序后只入队前 N 首”只能绕路。

## What Changes
- `--search-queue <查询>`、`--queue-playlist <名称>`、`--queue-playlist-next <名称>` 与 `--create-playlist <名称> --query <查询>` 支持 `--sort-by <字段>`（曲库排序字段）与 `--limit <N>`：在查询过滤后按字段排序并截断为前 N 首，再执行入队 / 建单；`--dry-run` 预览计数与文本摘要反映处理后的数量。
- 帮助行、校验文案、README、CHANGELOG 与测试同步（原先被拒绝的组合改为接受，并补充非法字段 / 非正 limit 的拒绝用例）。

## Capabilities
- `cli-launcher`：扩展上述入队与建单模式对修饰旗标的支持。

## Impact
- 代码：`cmd/music-tui/cli_args.go`、`cli_library.go`、`cli_queue.go`、`cli_playlist.go`、`main.go` 与测试。
- 文档：`README.md`、`CHANGELOG.md`。

## Non-Goals
- 不改变 `--sort-by` 对 `--create-playlist --track` 的路径顺序；不修改只读模式行为。
