## Why

曲库重扫（`scanDoneMsg`）会替换 `a.tracks` 并清理消失曲目的 `playlist_tracks` 引用，但不会重新加载歌单列表与当前打开歌单的曲目：`a.playlists[i].TrackCount` 仍是旧计数，`a.plTracks` / `a.trackCursor` 仍指向旧数据。用户停留在歌单 Tab 时按 `Ctrl+R` 重扫后，歌单列表计数与实际曲目列表不一致，且打开的歌单仍显示已被移出曲库的曲目（`playlistTracksLoadedMsg` 只有在其他操作时才到来）。

## What Changes

- `scanDoneMsg` 成功处理完曲库后，在存在 store 且歌单列表非空（或当前处于歌单 Tab）时返回刷新命令：重新加载歌单列表 `cmdLoadPlaylists()`，并在歌单曲目层级时额外用 `cmdLoadPlaylistTracks(当前歌单 ID)` 刷新 `plTracks` 与 `trackCursor`。
- 新增测试：停留在歌单曲目层级重扫后返回加载命令，歌单列表计数与曲目列表按新曲库恢复；Local Tab 重扫不额外加载歌单（除非歌单已加载过）。
- 更新 `library-ingestion` 与 `playlist-management` 规格，补充重扫后歌单视图同步场景。

## Capabilities

- `library-ingestion`：曲库重扫完成后歌单视图与计数保持一致。
- `playlist-management`：歌单曲目列表与计数随曲库重扫刷新。

## Impact

- 文件：`internal/tui/update.go`、测试文件。
- 不受影响：Local Tab 曲库列表重扫行为、歌单增删改操作、曲目播放与播放状态。
