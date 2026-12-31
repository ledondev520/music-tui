# Design
- `filterHistoryEntries(entries []store.RecentEntry, query string)` 与 `filterPlayStatEntries(entries []store.PlayStatEntry, query string)`：用 `library.TokenizeSearch` / `TokenASCIIFlags` / `TrackMatchesTokens` 过滤（与 `filterTracksByQuery` 相同），保留输入顺序。
- `runHistory` / `runTopPlayed` / `runHistoryJSON` / `runTopPlayedJSON` 增加 `query string` 参数：先过滤再 `sortHistoryEntries` / `sortTopPlayedEntries`、再 `limit`。
- `scrobbleEntries(st)` 返回后同样按 `query` 过滤；`runScrobbleExport(st, query string, ...)`、`runScrobbleExportJSON(st, query string, ...)` 打印过滤后计数。
- 校验：`playlistQuerySet` 允许集合增加 `historySet`、`topPlayedSet`、`historyJSONSet`、`topPlayedJSONSet`、`scrobbleExportSet`、`scrobbleExportJSONSet`；帮助与 README 行同步更新。
