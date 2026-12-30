# Design

## 存储 `DuplicatePlaylist(playlistID string) (Playlist, error)`

1. `SELECT name FROM playlists WHERE id = ?`；无行返回 `fmt.Errorf("duplicate playlist: id %q not found", playlistID)`。
2. 读取有效曲目：`SELECT pt.track_id FROM playlist_tracks pt INNER JOIN tracks t ON t.id = pt.track_id WHERE pt.playlist_id = ? ORDER BY pt.position ASC, pt.rowid ASC`。
3. 生成不重名副本名：基础名 `name + " (copy)"`；若已存在同名歌单，循环 `n = 2..` 尝试 `name + fmt.Sprintf(" (copy %d)", n)` 直到不冲突（以 `SELECT COUNT(*) FROM playlists WHERE name = ?` 判定）。
4. `CreatePlaylist(newName)` 创建新行（position 自增到末尾）；随后事务内 `INSERT INTO playlist_tracks(playlist_id, track_id, position) VALUES (?, ?, ?)` 逐条按顺序写入 0..n-1；出错时回滚并删除刚创建的歌单。
5. 返回新歌单（含 Name/CreatedAt/ID）。

## TUI

- 新动作 `actionPlaylistDuplicate ActionID = "playlist.duplicate"`，`y`，scope `scopePlaylistList`，Group groupObject，LabelKey `hint_playlist_duplicate`（"Duplicate"），DescKey `action_playlist_duplicate`（"Duplicate playlist" / "复制歌单"）。
- `handlePlaylistListAction`：`pl := a.currentPlaylist()`；`pl.ID == ""` 返回 nil；否则 `a.cmdDuplicatePlaylist(pl.ID)`。
- `cmdDuplicatePlaylist`：`a.st == nil` 返回空 `playlistsLoadedMsg{}`；调用 `st.DuplicatePlaylist`；成功时 `GetPlaylists` 返回 `playlistsLoadedMsg{playlists, focusPlaylistID: cp.ID, successMsg: fmt.Sprintf(T("playlist_duplicated"), cp.Name)}`；失败返回 `playlistsLoadedMsg{err}`。`playlistsLoadedMsg` 已支持 `focusPlaylistID`（映射过滤索引）与 `successMsg`。
- 过滤态下复制操作作用于当前显示光标对应的真实歌单；新副本若不匹配当前过滤词，列表仍刷新且不报错。
