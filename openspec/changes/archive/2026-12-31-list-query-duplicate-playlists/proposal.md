# 歌单、歌词偏移与重复组的 --query 过滤

## Why
`--list-playlists[-json]`、`--list-lyrics-offsets[-json]`、`--duplicate-report[-json]` 已支持 `--sort-by` / `--limit`，但还不能按名称/路径/标签筛选；`--scrobble-export[-json]` 支持 `--query` 却没有 `--limit`。用户想先筛出匹配的用户歌单或重复组再导出/处理，只能全量输出后用外部工具过滤。

## What Changes
- `--list-playlists[-json]` 支持 `--query <查询>`：与歌单列表搜索相同的查询语义（空白分隔多词 AND、双引号短语、大小写不敏感子串），匹配歌单显示名（`Favorites` 对内置收藏）；先过滤再排序再截断；文本与 JSON 结果一致。
- `--list-lyrics-offsets[-json]` 支持 `--query <查询>`：按与曲目搜索相同的标签语义匹配对应曲目（或按路径/ID 子串），文本模式跳过孤立键后按过滤结果截断，JSON 保留孤立键并对孤立键按键 ID 子串匹配。
- `--duplicate-report[-json]` 支持 `--query <查询>`：按与 `--search` 相同的搜索语义匹配组内任一成员曲目，保留任一成员匹配的整组（组内成员列表与 `best_format` 规则不变）；同时支持 `--limit <N>` 按组数截断。
- `--scrobble-export[-json]` 支持 `--limit <N>`：过滤后按从旧到新顺序只保留前 N 条，摘要计数与 JSON 数组随截断结果变化。
- 校验文案、帮助行、README、CHANGELOG 与测试同步。

## Capabilities
- `cli-launcher`：扩展四个只读/导出模式的修饰旗标支持。

## Impact
- 代码：`cmd/music-tui/cli_args.go`、`cli_playlist.go`、`cli_lyrics.go`、`cli_stats.go`、`cli_history.go`、`cli_common.go`、`main.go` 与测试。
- 文档：`README.md`、`CHANGELOG.md`。

## Non-Goals
- 不改变任何输出行/JSON 字段格式；不修改持久化数据。
