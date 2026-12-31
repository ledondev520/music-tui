# Design
- `runExportAllPlaylists(st, dir, query, sortBy string, limit int, absolute bool, ...)`：每个歌单 `GetPlaylistTracks` → `filterTracksByQuery` → `sortTracksByField` → `applyLimit` → `writeM3U`；循环体与单歌单导出一致。
- 校验：`playlistQuerySet` 允许配对集合增加 `exportAllSet`；`sortBySet` 增加 `exportAllSet`；`listLimitSet` 增加 `exportAllSet`；帮助与 README 行同步更新。
