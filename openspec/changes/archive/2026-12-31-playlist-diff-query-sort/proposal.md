# 歌单差异命令行的 --query / --sort-by / --limit

## Why
`--playlist-diff[-json]` 只能按源/目标/交集三种模式全量输出；用户想把差异结果按标签筛选（如只关心某艺术家）、按字段排序或只看前 N 首时缺少与其他只读列表一致的修饰旗标。

## What Changes
- `--playlist-diff` 与 `--playlist-diff-json` 支持 `--query <查询>`（与 `--search` 相同的搜索语义过滤差异曲目）、`--sort-by <字段>`（`title`、`artist_album`、`album`、`format`、`year`、`duration`、`added`，复用曲库排序）与 `--limit <N>`（截断曲目列表）。
- 文本模式的 `count` 摘要（`<N> tracks in <src> only` / `<N> common tracks` / `<N> tracks in <target> only`）与 JSON 的 `count`、`tracks` 均为过滤排序截断后的结果。
- `--query` / `--sort-by` / `--limit` 的允许模式、校验文案、帮助行、README 与 CHANGELOG 同步；新增参数与行为测试。

## Capabilities
- `cli-launcher`：扩展歌单差异两类只读模式对修饰旗标的支持。

## Impact
- 代码：`cmd/music-tui/cli_args.go`、`cli_playlist.go`、`main.go` 与测试。
- 文档：`README.md`、`CHANGELOG.md`。

## Non-Goals
- 不改变差异集合的计算语义与 `source` / `target` / `mode` 字段。
