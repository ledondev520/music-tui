# Design

## 存储

- `ShufflePlaylistWithRand(playlistID string, intn func(int) int) error`：
  - `intn == nil` 时使用 `rand.Intn`。
  - 事务内若 `playlistPositionsContiguous` 为真且 n>=2，直接在当前连续 position 上做 Fisher-Yates：`for i := n - 1; i > 0; i-- { j := intn(i + 1); if j != i { swap positions of rows at i and j (UPDATE two rows) } }`；否则 `orderedTrackIDs` 洗牌后 `rewritePositionsFrom(..., 0)`。统一走 `orderedTrackIDs` + `rewritePositionsFrom` 更简单也可接受（歌单长度小）；为避免不必要写入，n <= 1 直接返回 nil。
  - 洗牌只交换曲目 ID 在序列中的位置并写回连续 position，不丢曲目。
- `ShufflePlaylist(playlistID)` 调用 `ShufflePlaylistWithRand(playlistID, nil)`。

## TUI

- `actionPlaylistShuffle ActionID = "playlist.shuffle"`，`S`，`scopePlaylistTracks`，Group groupObject，rank 38（不与 `J`/`K` 冲突；曲目层栈中 `S` 未被占用），LabelKey `hint_shuffle`（"Shuffle"），DescKey `action_playlist_shuffle`（"Shuffle playlist order" / "随机重排歌单"）。
- `playlistTrackCtx().OnExtraKeys` 增加 `case actionPlaylistShuffle`：`pl := a.currentPlaylist()`；若 `len(a.plTracks) <= 1` 返回 `true, nil`；若 `a.plFiltered != nil` 先 `a.clearPlaylistSearch(false)` 清除过滤（光标复位）；`a.trackCursor = 0`；状态提示 `Shuffled N tracks`（N = len(a.plTracks)）2 秒过期；返回 `true, a.cmdShufflePlaylist(pl.ID)`。
- `cmdShufflePlaylist(id)`：`st == nil` 返回 `playlistTracksLoadedMsg{playlistID: id}`；调用 `st.ShufflePlaylist(id)`；随后 `GetPlaylistTracks` + `PlaylistTrackCount` 返回 `playlistTracksLoadedMsg`，列表替换后光标夹紧（既有 handler 已处理）。
- i18n：`hint_shuffle`、`action_playlist_shuffle`、`playlist_shuffled` = "Shuffled %d tracks" / "已随机重排 %d 首曲目"。
- 过滤时的提示：清除过滤后列表显示完整重排顺序。
