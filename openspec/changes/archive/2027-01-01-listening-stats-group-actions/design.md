# 设计

## 决策

- **线性可选光标**：新增 `listeningStatsSelectableLen = TopTracks + TopArtists + TopAlbums`，`lsCursor` 仍为单个 int，依次索引 Top tracks、Top artists、Top albums；Top genres 不可选中。`clampListeningStatsCursor` 夹紧到 `[0, selectableLen)`，为空时归零。`listeningStatsCursorRow` 给出光标对应的正文行号（含区块标题行）供 `keepListeningStatsCursorVisible` 滚动，渲染层对 artist/album 行以同一线性索引判断选中并使用 Top tracks 相同的选中配色。
- **组曲目解析**：复用收藏标记的匹配函数，抽出 `listeningStatsArtistMatch` / `listeningStatsAlbumMatch` 供渲染与组操作共用；`listeningStatsCursorGroup` 返回当前光标所在组（艺术家或专辑及其显示名），`listeningStatsGroupTracks` 从 `a.lsTracks`（当前已加载曲库）按匹配顺序返回曲目。
- **播放整组**：复用 `playlistPlayMsg{tracks, startPos: 0}`，与播放歌单一致替换本地可见曲目列表并播放首曲，同时关闭浮层。
- **整组入队**：与分组/歌单整批入队一致，先 `captureQueueUndo(undoQueueEnqueueOp)` 再一次循环 `enqueue`，`added > 0` 才 `commitQueueUndo`，否则提示 `queue_all_in_queue`，可被队列浮层 `u` 撤销。
- **整组收藏**：`globalAction` 的 `actionLike` 在收听统计浮层且光标位于组行时改走 `listeningStatsGroupLike`，返回异步命令查询数据库：组内任一成员在 Favorites 中则移出全部成员，否则加入未收藏成员，完成后由 `favoritesGroupChangedMsg` 更新 `favoriteSet` 与状态栏。
- **加入歌单与信息**：`a` 直接复用 `openAddToPlaylistOverlay(ids)` 的多曲目入口；`i` 让 `infoTarget` 在组行返回该组首曲；`c` 保持跳到最常播放行。

## 备选方案

- 仅当 Top tracks 为空时才允许操作首个组行：无法用键盘到达指定组且没有选中高亮，放弃。
- 新增独立组光标：与现有 `lsCursor` 双状态同步复杂，放弃。

## 文档职责

- 行为契约：`openspec/specs/playback-history/spec.md`、`openspec/specs/playback-queue/spec.md`。
- 用户文档：`README.md` 收听统计功能行。
- 变更记录：`CHANGELOG.md`。
