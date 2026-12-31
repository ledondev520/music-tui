# 新建歌单按查询预置曲目并扩展 --limit 到列表模式

## Why
`--create-playlist` 目前只能用 `--track <路径>` 逐个指定曲目，按搜索条件建歌单需要手动拼路径；而 `--limit` 只支持历史 / 最常播放，脚本截取长列表（整库、搜索结果、队列、歌单曲目）缺少统一手段。成熟 CLI 工具的 `--limit`/`--head` 语义可平滑复用到所有只读列表模式。

## What Changes
- `--create-playlist <名称> --query <查询>`：按与 `--search` 相同的查询语义从曲库匹配曲目（曲库默认顺序）预置新歌单；`--dry-run` 打印 `Would create playlist ...` 预览；`--track` 与 `--query` 互斥（退出 2）。
- `--limit <N>` 扩展为只读列表修饰旗标：`--list-tracks`（含 `--export-out` 导出）、`--list-tracks-json`、`--search`（含 `--export-out`）、`--search-json`、`--queue-tracks`、`--queue-json`、`--playlist-tracks`、`--playlist-tracks-json` 只输出前 N 条，摘要计数与 JSON 数组为截断后的数量。

## Capabilities
- `cli-launcher`：新增「新建歌单按查询预置曲目命令行」，修改「歌单曲目查询过滤」与「历史与统计命令行条数限制」。

## Impact
- 代码：`cmd/music-tui/cli_playlist.go`、`cli_library.go`、`cli_queue.go`、`cli_args.go`、`main.go` 与测试。
- 文档：`README.md`、`CHANGELOG.md`。

## Non-Goals
- 不改变 `--search-queue`、`--export-playlist`、`--export-queue` 的语义（`--limit` 不适用于它们）。
- 不新增旗标，不改动 TUI。
