## Context

歌单曲目层级按键在 `context_playlist.go` 的 `OnExtraKeys` 中处理；`undoRemove` 已支持 `undoKindRemove`（恢复单曲）与 `undoKindOrder`（按 `order` 恢复顺序，`playlistOrderMatches` 校验当前序列等于 `target` 才允许撤销）。`store.ClearPlaylistTracks` 删除全部 `playlist_tracks` 行；`store.InsertTrackAt` 逐首插入；`store.RewritePlaylistTracks` 只接受当前歌单内已有的曲目 ID。

## Decisions

1. **键位**：`C`，与队列/最近/最常播放/收听统计浮层清空键一致；`scopePlaylistTracks` 下 `C` 未占用。
2. **清空动作**：若当前歌单 `plTracks` 为空或 `pl.ID == ""` 直接返回不提示（或提示 `playlist_clear_empty`）。记录 `undoRemove{kind: undoKindOrder, playlistID: pl.ID, order: playlistIDSequence(a.plTracks), target: []string{}, cursorID: 当前选中 ID, expiresAt: now+playlistUndoWindow}`——空 `target` 使现有 `playlistOrderMatches` 恰好校验“当前歌单已被清空”，`restoredPlaylistOrder` 走 `len(undo.target) != len(undo.order)` 分支会从 store 重新加载被清空的曲目，但清空后曲目已不在歌单所以找不到——因此需要专门分支。
3. **恢复实现**：新增 `undoKindClear`。撤销时校验 `len(a.plTracks) == 0`（或与 `undo.target` 一致，空）与未过期，将 `a.plTracks` 恢复为按 `undo.order` 构造的曲目（从 `a.tracks` 曲库缓存取 `trackByID`，缺失的跳过），清空过滤，光标定位到 `cursorID` 原位置；返回 `cmdRestoreClearedPlaylist(undo.playlistID, undo.order)`：调用新 store 方法 `RestorePlaylistTracks`（事务内删除现有行并按序插入曲库中存在的 ID），成功后重新加载 `playlistTracksLoadedMsg`。
4. **状态栏**：清空后 `Cleared %d tracks from %s`（`playlist_cleared`）；撤销后沿用 `playlist_order_restored`。
5. **测试**：清空后 `plTracks` 为空、状态栏文案、store 中歌单计数为 0；`u` 撤销后顺序恢复且 `RestorePlaylistTracks` 写回；过期或之后被修改时撤销提示 `undo_expired`；空歌单按 `C` 不弹提示不记录 undo。
