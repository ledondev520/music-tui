## Why

`GetPlaylists`（`LEFT JOIN playlist_tracks`）与 `PlaylistTrackCount` 统计的是 `playlist_tracks` 原始行数，而 `GetPlaylistTracks` 通过 `INNER JOIN tracks` 跳过已从曲库删除的曲目（孤儿引用）。曲库同步删除曲目（`PruneMissing`）时也不清理 `playlist_tracks`，导致：

- 歌单列表显示的数量大于实际可播放曲目数；
- 孤儿引用持久累积，Favorites 等歌单出现“幽灵计数”。

## What Changes

- `PruneMissing` 在同一批删除曲目后清理指向不存在曲目的 `playlist_tracks` 行。
- `GetPlaylists` 的计数与 `PlaylistTrackCount` 只统计当前曲库仍存在的曲目（`INNER JOIN tracks`），与 `GetPlaylistTracks` 口径一致。
- 新增测试：曲库删除曲目后歌单计数下降、`GetPlaylistTracks` 与计数一致；`PruneMissing` 清理孤儿引用。
- 在 `playlist-management` 规格补充「孤儿引用清理与计数口径」需求。

## Capabilities

- `playlist-management`：新增「孤儿引用清理与计数口径」需求。

## Impact

- 文件：`internal/store/db.go`、`internal/store/playlist.go`、`internal/store/playlist_test.go` / `sync_test.go`。
- 不受影响：歌单顺序、位置唯一性、TUI 渲染。
