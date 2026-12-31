# Design
- 帮助/校验：`--query` 允许集合追加 `*listPlaylists`、`listPlaylistsJSON`、`listLyricsOffsetsSet`、`listLyricsOffsetsJSONSet`、`duplicateReportSet`、`duplicateReportJSONSet`；`--limit` 允许集合追加 `scrobbleExportSet`、`scrobbleExportJSONSet`、`duplicateReportSet`、`duplicateReportJSONSet`。重复组不做 `--sort-by`（保持组默认排序，仅支持 `--query`/`--limit`）。
- 歌单过滤：`filterPlaylistList(pls, query)` 复用 `library.TokenizeSearch` + `playlistNameMatches(displayName(pl), query)` 的语义（大小写不敏感、词项 AND），其中显示名 `Favorites` 对内置收藏。先过滤、再 `sortPlaylistList`、再 `applyLimitPlaylists`。
- 歌词偏移过滤：`filterLyricsOffsetEntries(entries, query)` 对路径与 ID 做大小写不敏感子串匹配（`strings.Fields` 拆词、词项 AND，忽略空词）；孤立键（Path == ""）仅匹配 TrackID。先过滤、再排序、再截断（文本模式仍先跳过孤立键再截断显示数）。
- 重复组过滤：`collectDuplicateGroups` 后保留任一组内曲目匹配 `filterTracksByQuery([]Track{t}, query)` 非空的组，再 `applyLimitGroups(groups, limit)`；`--limit` 截断组数；`--duplicate-report-json` 同样处理。
- Scrobble `--limit`：`runScrobbleExport(st, query string, limit int, ...)` 与 `runScrobbleExportJSON(st, query string, limit int, ...)` 在 `filterRecentEntries` 后截断前 limit 条（0 = 不截断）。
- 新辅助函数置于 `cli_common.go`。

## 验收
- `go test ./cmd/music-tui -run 'TestParseArgsListQuery|TestRunListQuery...'`。
