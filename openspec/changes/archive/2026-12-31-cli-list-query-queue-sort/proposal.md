# 列表与队列命令行支持 --query 过滤和 --sort-by 排序

## Why
`--query` 已能过滤搜索结果、歌单曲目与导出，`--sort-by` 已能排序搜索结果与歌单曲目，但整库列表（`--list-tracks[-json]`）还不能按查询筛选，队列列表（`--queue-tracks` / `--queue-json`）既不能过滤也不能按字段排序，只能看原始队列顺序。成熟 CLI 工具（fd、fzf、ripgrep 的过滤 / 排序修饰）对列表输出统一提供 filter + sort + limit 组合；本轮把这两个修饰旗标补齐到剩余两类只读列表，使所有只读列表模式行为一致。

## What Changes
- `--list-tracks`、`--list-tracks-json` 支持 `--query <查询>`：按与 `--search` 相同的查询语义过滤整库曲目（曲库默认顺序），再应用 `--sort-by` 与 `--limit`，`--list-tracks --export-out` 导出过滤后的 M3U。
- `--queue-tracks`、`--queue-json` 支持 `--query <查询>` 与 `--sort-by <字段>`：查询只保留仍在曲库且匹配的条目（JSON 不再输出缺失条目），排序按与 `--sort-queue` 相同的规则把仍在曲库的条目重排到原位置、缺失条目保持原索引；`--limit` 截断排序 / 过滤后的结果。
- 参数校验扩展 `--query` 与 `--sort-by` 的允许配对集合；不支持的模式或未知字段仍以 2 退出。

## Capabilities
- `cli-launcher`：新增「列表与队列查询排序命令行」。

## Impact
- 代码：`cmd/music-tui/cli_library.go`、`cli_queue.go`、`cli_args.go`、`main.go` 与测试。
- 文档：`README.md`、`CHANGELOG.md`。

## Non-Goals
- 不改变 `--export-queue` 与队列写入模式（`--sort-queue`、`--queue-*`）的行为。
- 不新增旗标。
