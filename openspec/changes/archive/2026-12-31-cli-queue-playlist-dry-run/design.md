# Design
- `runQueueFromPlaylist(st, name string, front bool, query string, dryRun bool, ...)`：加载歌单曲目后 `filterTracksByQuery(tracks, query)`，其余追加 / 插队头 / 去重 / 试运行逻辑不变。
- `runExportQueue(st, path, query string, absolute bool, sortBy string, limit int, ...)`：`queueListEntries(ids, byID, query, sortBy)` 已支持查询过滤（只保留库内匹配条目），`applyLimit` 截断后写 M3U。
- 校验：`playlistQuerySet` 允许配对集合增加 `queuePlaylistSet`、`queuePlaylistNextSet`、`exportQueueSet`；帮助与 README 行同步更新。
