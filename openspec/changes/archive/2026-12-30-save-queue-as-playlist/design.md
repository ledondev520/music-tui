# Design

## 存储

- `uniquePlaylistName(base string) (string, error)`：先尝试 `base`，存在则 `base (2)`、`base (3)`…（`SELECT COUNT(*) FROM playlists WHERE name = ?`）。`ImportPlaylist` 改用它；`DuplicatePlaylist` 保持 `(copy)` 语义不变。
- `CreatePlaylistFromTrackIDs(name string, ids []string) (Playlist, int, error)`：
  - `strings.TrimSpace(name)==""` 报错。
  - 去重并保留顺序，跳过空 ID；`SELECT 1 FROM tracks WHERE id = ?` 逐个校验存在性（队列长度很小，逐条查询可接受），缺失曲目跳过。
  - 用 `uniquePlaylistName` 取得不重名名称后 `CreatePlaylist`，事务写入 `playlist_tracks`（position 0..n-1），失败回滚并删除刚创建的歌单。
  - 返回 `(pl, len(validIDs), nil)`；无有效曲目时也创建空歌单返回 0（调用方已在空队列时拦截）。

## TUI

- `actionQueueSavePlaylist ActionID = "queue.save_playlist"`，`s`，scope `scopeOverlayQueue`，groupObject，rank 46，LabelKey `hint_queue_save`（"Save"），DescKey `action_queue_save_playlist`（"Save queue as playlist" / "队列保存为歌单"）。
- `handleQueueAction` `case actionQueueSavePlaylist`：若 `len(a.ids)==0` → `statusMsg = T("queue_empty")`，2 秒过期，返回 nil；否则返回 `a.cmdSaveQueuePlaylist()`。
- `cmdSaveQueuePlaylist()`：`st==nil` 返回 `queueSavedMsg{err: errors.New("no store")}`（用 fmt.Errorf）；拷贝 `ids := append([]string(nil), a.ids...)` 并 `name := T("queue_playlist_default")`；调用 `st.CreatePlaylistFromTrackIDs(name, ids)`；返回 `queueSavedMsg{name: pl.Name, count: count, err: err}`。
- `Update` `case queueSavedMsg`：错误 → `statusMsg = fmt.Sprintf(T("queue_save_error"), err)`；成功 → `fmt.Sprintf(T("queue_saved_playlist"), count, name)`；2 秒过期。不改队列、过滤、光标与浮层状态。
- i18n：`hint_queue_save`、`action_queue_save_playlist`、`queue_playlist_default`（"Queue"/"队列"）、`queue_saved_playlist`（"Saved %d tracks to %s"/"已将 %d 首曲目保存到 %s"）、`queue_save_error`（"Save failed: %s"/"保存失败：%s"）、`queue_empty`（"Queue is empty"/"队列为空"）。
