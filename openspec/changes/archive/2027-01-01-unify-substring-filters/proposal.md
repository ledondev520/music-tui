# Proposal: unify-substring-filters

## Why

共享搜索分词器（空白分隔 AND、双引号短语、`s:`/`a:`/`t:`/`f:`/`g:`/`y:` 字段前缀）已用于曲目搜索，但面向名称/路径/键值的过滤面语义不一致：歌单列表搜索（TUI 与 `--list-playlists`）经分词器后丢弃字段前缀并逐词匹配名称；`--list-lyrics-offsets` 只匹配路径或 ID 二者之一且不对孤立键以外的情况做 OR；`--list-settings` 不做双引号短语解析也不剥离字段前缀。用户输入 `"late night"` 或 `s:` 之类带引号短语/前缀时，各列表表现不同，与成熟应用的统一搜索体验不符。

## What Changes

- `library` 新增通用的多词项子串匹配辅助（`TokenizeSearch` 已有；以 `MatchTerms` 的形式按静态字段列表返回匹配结果的函数），供仅做子串匹配的列表复用，避免各自实现 AND/OR 逻辑。
- TUI 歌单列表搜索：继续按显示名 OR 匹配每个词项的去前缀词干（保持 `playlistNameMatches` 对前缀剥离的既有行为），但增加与曲目搜索一致的双引号短语支持（已由分词器提供）。
- `--list-settings`：`--query` 改为使用共享分词器（支持双引号短语、字段前缀剥离为词干），每个词项大小写不敏感地匹配设置键或值（AND）。
- `--list-lyrics-offsets`：每个词项大小写不敏感地匹配路径或曲目 ID 任一（OR 字段之间，AND 词项之间），孤立键仍只匹配 ID。

## Capabilities

- `library-browsing`：歌单列表搜索补充短语与前缀说明（MODIFIED 搜索需求段落补充场景）。
- `cli-launcher`：更新「设置列表过滤排序与截断」与「歌单与歌词偏移列表查询过滤」需求中的查询语义。

## Non-Goals

- 不改变曲目搜索的字段前缀集合，不新增前缀。
- 不改动过滤后的排序、截断与计数口径。
- 不改变空查询/参数校验行为。

## Impact

- `internal/library/search.go`、`internal/tui/playlist_list_search.go`、`cmd/music-tui/cli_common.go`、`internal/tui/i18n.go`（如需提示文案）、`README.md` 与相关测试和规格。
