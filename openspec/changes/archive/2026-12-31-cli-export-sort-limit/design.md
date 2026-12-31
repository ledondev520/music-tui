# Design
- `runExportPlaylist(st, name, outPath, query, sortBy string, limit int, absolute bool, ...)`：`GetPlaylistTracks` → `filterTracksByQuery` → `sortTracksByField` → `applyLimit` → `writeM3U`；摘要为截断后的 `len(tracks)`。
- `runExportQueue(st, path string, absolute bool, sortBy string, limit int, ...)`：复用 `queueTrackEntries` 与 `queueListEntries(ids, byID, "", sortBy)` 得到包含槽位顺序的条目，只写出 `present` 条目，再 `applyLimit` 截断，写 M3U 并打印 `Exported N tracks to <路径>`。
- 校验：`sortBySet` 配对花式集合增加 `exportPlaylistSet`、`exportQueueSet`；`listLimitSet` 配对集合增加 `exportPlaylistSet`、`exportQueueSet`；帮助与 README 行同步更新。
