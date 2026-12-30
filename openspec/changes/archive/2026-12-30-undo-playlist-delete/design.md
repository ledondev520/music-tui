# Design

- 删除快照结构 `undoPlaylistDelete{ID, Name, Position, TrackIDs, Favorites, NextFocusID, ExpiresAt}` 保存在 `PlaylistState`；`DeletePlaylist` 在删除前于同一事务读取歌单行与按 position 排序的有效曲目 ID，返回快照（Favorites 或不存在时返回空快照）。
- `RestorePlaylist` 不依赖 `CreatePlaylist`（避免重新生成 ID 与改名冲突），直接 `INSERT INTO playlists(id, name, created_at, position)`，随后逐条插入 `playlist_tracks`（position 0..n-1）；若 ID 已存在（期间新建了同 ID 歌单）则视为失败，避免静默覆盖。
- 撤销快照在以下情形失效：5 秒超时、没有快照、快照属于收藏歌单、当前歌单列表存在同名冲突但不做改名仍恢复原名、期间又删除了其他歌单（以删除/恢复操作序列号比对，任何 playlistsLoadedMsg 成功刷新都使旧快照失效）。
- 键位 `u` 仅在 `playlist.list` 作用域绑定 `playlist.undo_delete`；`playlist.tracks` 的 `u` 仍为 `playlist.undo`，不影响 `TestKeymapFinalKeyTable` 的混合作用域断言。
- `Store.RestorePlaylist` 返回 `Playlist`（含 TrackCount），TUI 恢复后调用 `cmdLoadPlaylists` 刷新列表并把光标聚焦到恢复的歌单。

## 验证

- store 单测覆盖 `DeletePlaylist` 快照与 `RestorePlaylist` 往返（含顺序、位置夹紧、重复 ID 失败）。
- TUI 单测覆盖删除后 `u` 恢复、超时、无快照、期间再删除失效、过滤态。
- 全套门禁与 golden 刷新。
