# 历史与统计命令行支持 --query 过滤

## Why
`--history[-json]`、`--top-played[-json]`、`--history --export-out`、`--top-played --export-out` 与 `--scrobble-export[-json]` 只能整段输出历史 / 统计，虽然已有 `--sort-by-field` 与 `--limit`，但无法只看某个艺术家 / 某张专辑的收听记录。`--query <查询>` 已能过滤搜索结果、歌单曲目、整库列表与队列列表；补齐最后两类只读列表即可让所有只读列表共享同一套过滤语义（先 `--query` 过滤，再 `--sort-by-field` 排序，再 `--limit` 截断）。

## What Changes
- `--history`、`--history-json`、`--top-played`、`--top-played-json` 接受 `--query <查询>`：按与 `--search` 相同的查询语义过滤条目（曲目维度），M3U 导出 `--export-out` 只写匹配条目，摘要计数 / JSON 数组为过滤后的数量。
- `--scrobble-export`、`--scrobble-export-json` 接受 `--query <查询>`：只输出匹配的播放记录，`<N> plays` 与 JSON 长度为过滤后的条数。
- `--query` 校验允许 `--history`、`--history-json`、`--top-played`、`--top-played-json`、`--scrobble-export`、`--scrobble-export-json` 配对；空白查询或不支持的配对仍以 2 退出。

## Capabilities
- `cli-launcher`：新增「历史与统计查询过滤命令行」。

## Impact
- 代码：`cmd/music-tui/cli_history.go`、`cli_args.go`、`main.go` 与测试。
- 文档：`README.md`、`CHANGELOG.md`。

## Non-Goals
- 不改变 `--history-json` 的默认排序、`--sort-by-field` 与 `--limit` 语义，不新增旗标。
