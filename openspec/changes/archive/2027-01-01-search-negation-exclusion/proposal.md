## Why

搜索目前只有 AND 正向词项，用户无法排除某个艺术家、格式或专辑（例如“除去 live 版本”“只要 FLAC 以外”）。成熟搜索/Finder/音乐库工具普遍提供 `-term` 排除语法；在现有分词器上加一个否定标记即可覆盖全部使用共享搜索语义的入口（TUI 本地库、歌单曲目、队列/最近/最常/重复/收听统计浮层、添加面板、歌单列表与设置列表过滤、全部 CLI `--query` 与 `--search`、收听统计聚合）。

## What Changes

- `internal/library/search.go`：`SearchToken` 增加 `Negated bool`；分词器支持 `-term` 与 `-prefix:term`（含 `-"quoted phrase"`），`-` 后无内容时按普通文本处理；`TrackMatchesTokens` / `SearchToken.Match` 对否定词项要求“不命中”；新增 `SearchTermsMatch(fields []string, tokens []SearchToken)` 供子串匹配列表复用否定语义，`MatchSubstringTerms` 与 `MatchTrackQuery` 保持签名不变。
- 错误/提示文案：搜索占位符与 `/` 帮助行补充 `- 排除` 提示（中英文）。
- 文档：README 搜索过滤行与快捷键表、CHANGELOG。

## Impact

- Affected specs: library-browsing
- Affected code: internal/library/search.go, internal/tui/i18n.go, internal/tui/search.go, internal/store/listening_stats.go, cmd/music-tui
