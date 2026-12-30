# Design

## 存储

- 迁移 v7：`ALTER TABLE playlists ADD COLUMN position INTEGER NOT NULL DEFAULT 0;` 旧行默认值 0，`GetPlaylists` 在 position 相同时回退 `created_at ASC, rowid ASC`，原有顺序不变。
- 排序 SQL：`ORDER BY CASE WHEN p.id = 'favorites' THEN 0 ELSE 1 END, p.position ASC, p.created_at ASC, p.rowid ASC`。
- `CreatePlaylist` 插入 position 为 `COALESCE(MAX(position)+1, 0)`，保证新歌单排在末尾。
- `MovePlaylist(playlistID string, delta int) error`：
  - `playlistID == FavoritesPlaylistID` 或 `playlistID == ""` → nil（无效果）。
  - 事务内按 `created_at ASC, rowid ASC` 读取非收藏歌单的 `(id, position)`；为了尊重自定义顺序，读取时按 `position ASC, created_at ASC, rowid ASC`。
  - 找到 id 的下标 i，目标 j = i + delta；越界返回 nil。
  - 交换 ids[i] 与 ids[j]，将全部非收藏歌单 position 依次重写为 0..n-1。
- 无需新增索引；歌单数量小。

## TUI

- 新动作 `actionPlaylistListMoveDown ActionID = "playlist.list_move_down"`（`J`，label `hint_move_playlist`、desc `action_playlist_list_move_down`），`actionPlaylistListMoveUp`（`K`，同样 label），scope `scopePlaylistList`，groupObject，rank 同曲目移动。
- `handlePlaylistListAction`：
  - `actionPlaylistListMoveDown` / `actionPlaylistListMoveUp`：取 `pl := a.currentPlaylist()`；若 `pl.ID == "" || pl.ID == store.FavoritesPlaylistID` 返回 nil；调用 `a.cmdMovePlaylist(pl.ID, delta)`。
  - 若当前列表过滤生效，光标在过滤结果中随 `playlistsLoadedMsg` 的 `refreshPlaylistListFilter(prevPlID)` 保持在被移动歌单上；未过滤时 `playlistsLoadedMsg` 在 `refreshPlaylistListFilter` 之后按 `msg.focusPlaylistID` 定位光标。
- `cmdMovePlaylist(id, delta)` 调用 `st.MovePlaylist`，然后 `GetPlaylists`，返回 `playlistsLoadedMsg{playlists, focusPlaylistID: id}`。`MovePlaylist` 重复边界移动无效果时仍返回同一列表且光标不变。
- `playlistsLoadedMsg.focusPlaylistID` 仅在放歌单顺序调整时设置；其他加载不受影响。
