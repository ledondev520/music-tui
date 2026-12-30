## Context

共享列表 `TrackListContext` 已有 `ShowSearchBar`、`Count`、`TrackAt`、`CursorPos`、
`PlayingPos` 等回调；本地 tab 的搜索状态分散在 `LibraryState`（`filteredIdxs`、
`posByID`、`lastQuery`、`applyFilter`）和 `searchInput`。

## Decisions

- 在 `PlaylistState` 增加歌单内搜索状态：
  - `plFiltered []int`（位置索引，指向 `plTracks` 下标；nil 表示未过滤）
  - `plSearchQuery string`（当前歌单内查询）
  - `plSearchActive` 由 `a.activeOvl == overlaySearch` + `ShowSearchBar` 推导；共享
    `searchInput` 与 `overlaySearch` 复用（同一时间只能开一个搜索框）。
- `playlistTrackCtx` 的 `ShowSearchBar` 改为 `true`；`Count/TrackAt/CursorPos/
  PlayingPos` 在 `plFiltered != nil` 时读过滤视图；`CursorPos` 仍指向
  `plFiltered` 内的位置（即过滤后的下标），未过滤时指向完整列表下标。
- 新增 `a.applyPlaylistFilter()`（只作用于歌单层）：
  - 读 `searchInput.Value()`，trim；若为空 → 清空 `plFiltered`/`plSearchQuery`，
    光标还原到当前曲目或夹紧；
  - 否则 `selectTrackIndices(a.plTracks, query, formatPref)` 得到过滤后的下标，
    存 `plFiltered`；光标夹紧。
- 在 `forwardToInput(scopeInputSearch)`：当 `a.activeTab == tabPlaylist &&
  a.depth == playlistDepthTracks` 时调用 `applyPlaylistFilter()` 而不是
  `syncSearchLibraryView(true)`/`a.applyFilter()`（避免污染 Local 列表）。
- `handleSearchAction`：`actionSearchPlay` 播放当前 `plFiltered` 视图的光标曲目
  （通过 `activeTrackListCtx()` 判断当前是否歌单层）；`actionSearchCancel` 清空
  输入并 `applyPlaylistFilter()` 恢复完整歌单。
- `handleSharedTrackListAction`：`actionClearFilter` 与 `actionCancel` 的“可见
  过滤”分支增加歌单搜索判断，清除歌单过滤并清空 `searchInput`。
- `library.search` 绑定加入 `scopePlaylistTracks`；`playback.play` 等现有绑定不变。
- 歌单数据变更（`playlistTracksLoadedMsg` 在歌单层、移除/撤销）后，若
  `plSearchQuery != ""` 调 `applyPlaylistFilter()` 重算；离开歌单曲目层
  （回到列表/切换 tab）清空 `searchInput`（若正用于歌单搜索）与 `plFiltered`。
- 头部渲染：`searchActive` 分支已由共享渲染器处理；`filterChip` 在
  `ShowSearchBar && activeOvl != overlaySearch && searchQuery != ""` 时出现；
  `searchQuery` 在歌单层读 `searchInput.Value()` 即可（与本地共用）。
- `headerTitle` 在搜索态时共享渲染器不显示；列表体行数按 `plFiltered`。

## Risks

- 光标语义：过滤后 `trackCursor` 是过滤列表下标，删除/移动等 `OnExtraKeys`
  使用 `trackCursor` 访问 `plTracks` 的地方必须映射到真实 `plTracks` 下标。
  `playlistTrackCtx` 的 `OnExtraKeys`（move/remove/addTrack）与 `LikeTarget`
  需要一个“当前选中真实曲目” helper `playlistCursorTrack()`：若 `plFiltered != nil`
  取 `plTracks[plFiltered[trackCursor]]`。移动/移除操作在过滤态下语义为操作当前
  选中曲目，操作后重算过滤。
- 与本地搜索切片复用：`searchInput` 的占位符/宽度在两种上下文间一致。
