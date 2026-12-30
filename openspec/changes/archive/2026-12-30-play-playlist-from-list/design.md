# Design

- 动作ID `playlist.play`，作用域仅 `scopePlaylistList`，键 `P`（`I`/`H` 已被整单入队占用，`P` 未被使用），`groupPrimary` 优先级 91? `Enter` 为 90，`P` 也用 90 但排序按 action 名稳定；用 `groupObject` 50 与跳转类相邻会使提示排入浮层对象组；选择 `groupObject` 50（与 `Open playlist` 同组显示）。`hint_play` / `action_play_playlist`。
- 处理逻辑放 `handlePlaylistListAction` `case actionPlaylistPlay:`：
  - 取 `pl := a.currentPlaylist(); pl.ID == ""` 返回 nil；
  - 返回 `cmdPlayPlaylist(pl.ID, 0)`（既有函数：加载歌单曲目并返回 `playlistPlayMsg{tracks, startPos: 0}`；`Update` 中 `playlistPlayMsg` 分支已替换 `filteredIdxs`、失效 `shuffleIDs`、定位光标并播放首项）。
  - 但需要先关闭过滤（保持列表层状态干净）：清空 `plListFiltered/plListQuery/plListAnchor` 与共享输入（同 `actionOpenPlaylist` 的处理）。保持 `activeTab` 与 `depth` 不变（列表仍显示当前页，选中行 pin 到该歌单）。
  - 空歌单由 `cmdPlayPlaylist` 返回带 `playlist_tracks_empty` 错误的 `playlistPlayMsg`，`Update` 显示 `playlist_load_error` 前缀? 检查实际：`playlistPlayMsg` err 分支显示 `playlist_load_error + ": " + err`；为一致的空歌单提示，在 `handlePlaylistListAction` 不预取数据，接受该消息行为。

## 备选方案

- 复用 `actionOpenPlaylist` + `actionPlay` 两级：会改变层级且需要异步消息，否决。
