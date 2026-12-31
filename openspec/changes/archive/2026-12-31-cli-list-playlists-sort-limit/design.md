# Design
- `validPlaylistSortBy(field)`：`name`、`tracks`、`duration`、`added`（空字段合法并等价默认顺序，由调用方跳过排序）。`--sort-by` 校验按配对模式选择字段集：`listPlaylistsSet || listPlaylistsJSONSet` 用 `validPlaylistSortBy`，`listLyricsOffsets*` 用 `validLyricsOffsetSortBy`，其余用 `validSortByField`。
- `sortPlaylistList(pls []store.Playlist, sortBy string)` 在 `cli_common.go` 或 `cli_playlist.go` 中实现：`sort.SliceStable`，`name` 用 `strings.ToLower` 比较并按收藏优先（`pl.ID == store.FavoritesPlaylistID` 排最前）；`tracks` 降序、相同时比较显示顺序索引；`duration` 降序；`added` 按 `CreatedAt` 升序（零时间排后）、相同保持原顺序。由于 `GetPlaylists` 返回切片本身即显示顺序，稳定排序天然保序，不需要额外索引。
- `runListPlaylists(st, sortBy string, limit int, ...)` 与 `runListPlaylistsJSON(...)`：`GetPlaylists` → `sortPlaylistList` → `applyLimitPlaylists(pls, limit)`；文本与 JSON 共用同一结果。
