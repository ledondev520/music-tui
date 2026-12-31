# Design: 歌单去重命令行

## 语义

`playlist_tracks` 以 `(playlist_id, track_id)` 为主键，同一 track ID 不会重复，因此按曲目 ID 去重是无意义操作。CLI 采用与 TUI「无损优先」过滤一致的歌曲身份：`strings.ToLower(DisplayArtist) + "\x00" + strings.ToLower(Album) + "\x00" + strings.ToLower(DisplayTitle)`。遍历 `GetPlaylistTracks(pl.ID)`（歌单顺序）：每个身份保留 `library.QualityOf(Format())` 最高的一条，同分保留先出现者；结果数量少于原数量时用 `ReorderPlaylist(pl.ID, keptIDs)` 写回（重写 position 为 0..n-1）。

`ReorderPlaylist` 要求传入的 ID 集合与当前歌单曲目集合完全相同，因此删减重复项改用 `RewritePlaylistTracks(pl.ID, ids)`：事务内 `DELETE FROM playlist_tracks WHERE playlist_id = ?` 后按顺序重新插入 ids（`INSERT OR IGNORE`），并校验 ids 均为当前歌单有效曲目。

## 输出与退出码

- 成功：`Deduplicated <原名称>: removed <N> tracks`（`favorites` 使用 `Favorites`）。
- 无重复：同样输出 `removed 0`，不写库。
- 歌单不存在：`music-tui: playlist not found: <名称>` 退出 1。
- 空名称：`music-tui: --dedupe-playlist requires a playlist name` 退出 2；冲突模式由 `modeCount` 统一处理。
