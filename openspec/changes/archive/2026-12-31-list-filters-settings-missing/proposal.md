# 缺失文件与设置列表的 --query / --sort-by / --limit

## Why
`--list-tracks`、`--queue-tracks`、`--list-playlists`、`--list-lyrics-offsets` 等只读列表模式已统一支持 `--query` 过滤、`--sort-by` 排序与 `--limit` 截断；`--missing-files[-json]` 与 `--list-settings[-json]` 仍只能全量输出。自动化脚本（清理缺失文件前先按艺术家筛选、查看前 N 项设置）需要与其他列表一致的修饰旗标。

## What Changes
- `--missing-files` / `--missing-files-json` 支持 `--query <查询>`（与 `--search` 相同的搜索语义，过滤缺失曲目标签）、`--sort-by <字段>`（`title`、`artist`、`album`、`format`、`year`、`duration`、`added`，复用曲库排序）与 `--limit <N>`；文本行的 `<N> missing files` 摘要与 JSON 数组均为过滤排序截断后的结果。
- `--list-settings` / `--list-settings-json` 支持 `--query <查询>`（按键或值的大小写不敏感子串匹配，支持空格分隔多词 AND）、`--sort-by <字段>`（`key` 默认升序、`value` 按值升序，键为次级排序）与 `--limit <N>`。
- 帮助行、校验错误信息、README 与 CHANGELOG 同步；新增测试覆盖参数接受/拒绝与过滤排序截断结果。

## Capabilities
- `cli-launcher`：扩展缺失文件、设置列表两个只读模式对修饰旗标的支持。

## Impact
- 代码：`cmd/music-tui/cli_args.go`、`cli_stats.go`、`cli_data.go`、`cli_common.go`（设置排序辅助）、`main.go` 与测试。
- 文档：`README.md`、`CHANGELOG.md`。

## Non-Goals
- 不改变 `--duplicate-report[-json]`、`--paths[-json]`、`--session[-json]` 的输出。
- 不新增 CLI 模式。
