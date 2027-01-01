## Context

共享搜索管线：`TokenizeSearch` 产出一组 `SearchToken{Field, Term}`；`TrackMatchesTokens` 对所有 token 取 AND；`MatchSubstringTerms` 把同一分词结果用于标题/艺术家/名称/设置项子串匹配；`listening_stats.go`、TUI `selectTrackIndices`/`selectDrilldownIndices`、CLI `matchLibraryTracks`/`filterTracksByQuery`/`filterPlayStatEntries`/`queueListEntries` 都消费这些函数。

## Decisions

1. **语法**：词项开头的单个 `-` 表示排除。`-blue`、`-s:miles`、`-a:"kind of blue"` 均为否定；`-` 后为空（单独的 `-`、`-"..."` 空短语）或后面紧跟空白时按普通文本处理，避免把用户输入的 `-` 吞掉。引号内的 `-` 不算否定（`"-blue"` 是字面短语）。`+` 不做特殊处理（保持字面）。
2. **数据模型**：`SearchToken.Negated bool`；新增 `(SearchToken) matches(track, ascii) bool` 不导出，对外保持 `TrackMatchesTokens(t, tokens, ascii)`。否定 token 的 ASCII 预计算同样放进 `TokenASCIIFlags`（基于去除前缀后的 Term）。
3. **子串列表**：新增 `SearchTermsMatch(fields []string, tokens []SearchToken) bool`：无 token 返回 true；否则每个 token（含否定）用 `ContainsFoldPre` 检查任一 field，否定 token 必须全部 field 都不命中。`MatchSubstringTerms` 改为 `SearchTermsMatch(fields, TokenizeSearch(raw))`。
4. **空否定**：`-` 单独或 `-" x"` 去空白后 `Term == ""` 的 token 由分词器丢弃（与原空词项丢弃一致），`s:` 裸前缀携带语义在否定下同样适用（`-s: miles` → 否定 artist=miles）。
5. **文档/提示**：TUI `search_placeholder` 与 `action_search` 文案末尾追加 `  - exclude` / `  - 排除`（golden help 更新）；README 搜索过滤功能行与快捷键表 `/` 行同步。
