# Design: group-shuffle-play

- 新 ActionID `actionGroupShufflePlay = "library.shuffle_play_group"`，绑定 `S`，scopes = `scopeGroup`（分组视图实际作用域为 `scopeGroup, scopeLocalGroups, scopeGlobal`，与 `actionPlayGroup` 同一组）。
- `handleGroupAction` 新增 `case actionGroupShufflePlay`：
  - 校验 `groups` 非空与光标有效；
  - 构造有效 ID 列表（`findTrackByID` 过滤）；
  - 调用 `enterGroup()` 切换 `drilldown`（若返回 cmd 说明逻辑不同，与 `actionPlayGroup` 一致处理：`enterGroup` 会设置 `drilldown` 并返回 `applyFilter` 相关 cmd；我们需在进入后重排 `filteredIdxs`）；
  - 与 `actionPlayGroup` 同样的进入路径后，基于当前 `filteredIdxs` 对应的 tracks 用 Fisher-Yates（`playlistShuffleRand`）打乱得到 `shuffled []library.Track`；
  - 参照 `playlistPlayMsg` 的处理：将 `filteredIdxs` 重写为打乱后的 track 索引、`rebuildFilteredPos`、`recalcLocalTotalDur`、`shuffleIDs = nil`、`cursorPos = 0`、`syncRowMarquee`，返回 `cmdPlayTrack(0)`。
- 为可测试性，新增 helper `(a *App) shuffleGroupPlay()` 返回 `tea.Cmd`，在 helper 内部完成上述逻辑，测试可直接断言 `filteredIdxs` 顺序或注入 `playlistShuffleRand`。

## 备选方案

- 仅调用 `playlistPlayMsg` 机制：分组视图进入下钻后 `filteredIdxs` 尚未更新（`enterGroup` 可能已设置 drilldown 并调用 `applyFilter`），直接打乱 `filteredIdxs` 更简单一致。
- 复用 `cmdShufflePlayPlaylist`：被否决——分组不是歌单，没有 playlist ID。
