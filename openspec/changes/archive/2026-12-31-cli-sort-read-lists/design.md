# Design
- `runSearchTracks(st, query, queue, dryRun, sortBy, limit, ...)`、`runSearchExport(st, query, path, absolute, sortBy, ...)`、`runSearchJSON(st, query, sortBy, limit, ...)`：匹配后若 `sortBy` 非空调用 `library.SortTracks(matched, library.ParseSortOrder(sortBy))`（与 `--list-tracks` 相同），再应用 `--limit`；`--search-queue` 调用传空 `sortBy` 保持现行为。
- `runPlaylistTracks(st, name, query, sortBy, limit, ...)` 与 `runPlaylistTracksJSON(...)`：`filterTracksByQuery` 之后再 `library.SortTracks`，最后 `applyLimit`。
- 校验：`sortBySet` 配对集合扩展 `searchSet`、`searchJSONSet`、`playlistTracksSet`、`playlistTracksJSONSet`；帮助 `--sort-by` 行与 README 行同步补充。
