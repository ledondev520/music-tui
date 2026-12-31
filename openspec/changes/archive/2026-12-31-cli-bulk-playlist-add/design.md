# Design: 命令行按搜索结果批量增减歌单曲目

## 关键决策

- **复用 `matchLibraryTracks(st, query)`**：与 `--search` / `--search-json` / `--search-queue` 共用匹配函数和库默认顺序；不复制搜索语义。
- **添加实现**：对每个匹配曲目调用 `IsTrackInPlaylist` 判断，未在歌单中的逐个 `AddTrackToPlaylist(pl.ID, id, count)`（先 `PlaylistTrackCount` 取初始 count 循环递增），与 `runPlaylistAddTracks` 相同做法；返回 added 计数。
- **移除实现**：对匹配曲目若在歌单中则 `RemoveTrackFromPlaylist`，返回 removed 计数。
- **旗标命名**：`--query <查询>` 是新的修饰旗标（不计入 `modeCount`），只在 `--playlist-add-search` / `--playlist-remove-search` 下有效；`--playlist-add-search` 与 `--playlist-remove-search` 计入 `modeCount` 且彼此互斥。
- **收藏显示名**：复用 `playlistDisplayName(pl)`（`Favorites`）。

## 备选方案

- 复用 `--search <查询>` 作为查询来源：它本身是模式，扩展为修饰符会破坏既有互斥语义与测试，放弃。
