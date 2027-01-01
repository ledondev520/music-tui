# Design: unify-substring-filters

- 共享分词器 `library.TokenizeSearch` 已产出小写词干 `SearchToken{Field, Term}`；列表过滤只需要词干的 AND 子串匹配。
- 在 `internal/library` 新增 `MatchSubstringTerms(fields []string, raw string) bool`：空查询返回 true；对每个 token 的 Term，任一小写字段包含该 Term 即命中；所有 token 都命中才返回 true。内部分别用 `ContainsFoldPre` 走 ASCII 快路径。
- TUI `playlistNameMatches` 改为调用该辅助（字段列表 `{name}`），`--list-settings` 的 `filterSettingsPairs` 改为调用该辅助（字段列表 `{key, value}`），`filterLyricsOffsetEntries` 对每个条目调用该辅助（字段列表为路径存在时的 `{path, id}` 或不存在的 `{id}`），从而三者语义统一且支持双引号短语与字段前缀剥离。
- `queryTerms`/`matchesAllTerms` 在 `cli_common.go` 中只被上述函数使用，改为保留给歌单列表过滤（`filterPlaylistList`）或一并改为调用新辅助；若改为调用辅助则删除旧实现避免死代码。
- 备选方案：让列表过滤也支持 `y:`/`g:` 等字段——列表项没有这些字段，前缀剥离为词干是已有约定，不引入新语义。
