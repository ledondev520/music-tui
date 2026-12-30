# Design

- 动作ID：`queue.playlist_append` / `queue.playlist_play_next`，分组 `groupObject`，键 `I` / `H`，作用域仅 `scopePlaylistList`。
- 处理逻辑放 `keys_playlist.go` 的 `handlePlaylistListAction`：
  - 取 `pl := a.currentPlaylist(); pl.ID == ""` 时无操作；
  - 通过 `a.cmdLoadPlaylistTracks` 异步获取有效曲目会引入消息往返；歌单列表已有缓存无效，改为同步读取：为保持 `tea.Cmd` 异步原则，返回新消息 `playlistQueuedMsg{name, ids, added, existed, front}` 的命令 `cmdQueuePlaylist(pl.ID, pl.Name, front)`，goroutine 中 `st.GetPlaylistTracks(pl.ID)` 取有效曲目（INNER JOIN 自动跳过缺失曲目）；
  - `Update` 收到消息后按顺序把 `ids` 中未在队列中的曲目 enqueue（front 时为倒序逐个插到头部），统计 added/existed；状态栏：
    - 歌单无有效曲目：`playlist_queue_empty`（"Playlist has no tracks to queue" / "歌单没有可入队的曲目"）
    - added==0 且 existed>0：`queue_all_in_queue`（"All %d tracks already queued" / "%d 首曲目均已在队列中"）
    - added>0：`playlist_queued`（"Queued %d tracks from %s" / "已将 %s 的 %d 首曲目加入队列"）——注意参数顺序统一。
  - 状态消息 2 秒过期。
- 由于 `currentTrack`、队列持久化（退出时 `queue_ids`）等既有机制不变，无需额外持久化。

## 备选方案

- 复用 `enqueueTrackFeedback` 逐首提示：会反复覆盖状态栏，只保留一次汇总提示更清晰。
