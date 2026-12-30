# Design

## 解析与匹配

- 词项结构：`searchToken{field searchField; term string}`；`term` 已小写化。
- `tokenizeSearch(raw string) []searchToken`：扫描字符，双引号内空白不切分、引号字符本身丢弃且引号内连续空白折叠为单个空格；剥离引号后按现有单关键词规则解析前缀（引号开头的词项无前缀）。未闭合引号宽松处理为延续到末尾。空词项丢弃；裸前缀（如 `g:` 后直接是空格或其他带前缀词项）将其字段带给下一个无前缀词项，行尾裸前缀忽略。
- 单关键词入口 `parseSearchQuery(raw) (searchField, string)` 保持不变供既有单测与文档使用；`matchTrackQuery`、`selectTrackIndices`、`selectDrilldownIndices` 改为先 `tokenizeSearch` 再逐词 `trackMatchesQueryPre`，所有词命中才命中。无词项时视为全匹配（等价旧空查询）。
- 前缀后仅含空格（`g:`）解析为 `term=""`，该词项视为忽略（匹配所有），保持旧行为。
- 性能：每词项 ASCII 预计算一次（`isASCII(q)`）；性能基准 `a:album 5`、`t:track 99` 仍覆盖多词路径。

## 歌单列表

- `playlistNameMatches(name, raw string) bool`：用同一 `tokenizeSearch` 得到词项（忽略字段前缀语义，直接使用词项原文作为子串），所有词项均需大小写不敏感包含于显示名称；无词项则匹配。`applyPlaylistListFilter`/`refreshPlaylistListFilter` 共用该辅助。

## 备选方案

- 仅替换 `parseSearchQuery` 返回结构：会破坏既有单测与调用签名，改新增多词入口更小改动。
- 支持 OR/NOT 语法：超出个人播放器需要，且与现有占位提示不匹配，不做。
