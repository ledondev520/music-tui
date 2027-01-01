## Context

`runFavoriteTracks(st, paths, add, dryRun, stdout, stderr)` 解析路径为 ID，按 `IsTrackInPlaylist(FavoritesPlaylistID)` 判断成员变化，计数并打印 `Favorited N tracks` / `Unfavorited N tracks`（dry-run `Would ...`）。`matchLibraryTracks(st, query)` 返回共享搜索语义（字段前缀、引号短语、`-` 排除）命中的曲目；`st.AddTrackToPlaylist(FavoritesPlaylistID, id, count)` 追加，`st.RemoveTrackFromPlaylist` 移除。

## Decisions

1. **旗标**：`--favorite-search` 与 `--unfavorite-search` 均为可重复 `stringListFlag`，每个查询必须非空白（错误 `music-tui: --favorite-search requires a non-empty query`，退出 2）。二者互斥（同时给出退出 2），也不能与 `--favorite` / `--unfavorite` 同时给出（退出 2）。
2. **匹配**：对每条查询调用 `matchLibraryTracks` 并合并 ID（按首次出现去重）；加入时跳过已收藏，移出时跳过未收藏；摘要与 `runFavoriteTracks` 一致。`--dry-run` 只计数不写库。
3. **模式**：在 `modeCount` 中与 `favoriteSet`/`unfavoriteSet` 归为同一条目 `favoriteSet || unfavoriteSet || favoriteSearchSet || unfavoriteSearchSet`，冲突提示按具体旗标输出。
4. **测试**：解析接受/拒绝；搜索加入（含 `-` 排除词项、重复查询去重、已收藏跳过）；搜索移出；dry-run 不改库。
