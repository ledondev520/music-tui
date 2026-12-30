# Design

## 状态与索引映射

- `PlaylistState` 追加：
  - `plListFiltered []int`：过滤激活时，显示位置 → `a.playlists` 真实下标；`nil` 表示未过滤。
  - `plListQuery string`：已生效的过滤查询（TrimSpace 后）。
- 显示层统一走三个辅助：
  - `playlistListViewLen()`：过滤时为 `len(plListFiltered)`，否则 `len(playlists)`。
  - `playlistListIndexOf(pos)`：显示位置 → 真实下标（无效返回 -1）。
  - `playlistListAt(pos)` / `playlistListCursor()`：显示位置/光标处的 `store.Playlist`。
- `listCursor` 在过滤激活时是显示索引；`currentPlaylist()` 改为 `playlistListAt(a.listCursor)`，返回真实歌单；未过滤时等价于 `a.playlists[a.listCursor]`（保持既有行为，手写测试状态无过滤也能用）。
- 过滤条件：`strings.Contains(strings.ToLower(playlistDisplayName(pl)), q)`；收藏歌单用当前语言的本地化名称参与匹配，使其可被本地化关键词检索。
- 应用顺序：`applyPlaylistListFilter()` 在查询文本变化时重建显示表；查询不变时保留光标（若仍存在），否则夹紧到 0。清空查询时把光标还原到之前选中歌单在完整列表中的真实下标。

## 渲染与交互

- `renderPlaylistListLevel`：
  - `searchActive := a.activeOvl == overlaySearch && a.activeTab == tabPlaylist && a.depth == playlistDepthList`：头部替换为搜索输入行（与共享曲目列表同款：搜索图标 + input，宽度 `syncSearchInputWidth(innerW)`），下方接 `renderFooterChips(scopeInputSearch)`；布局与 `renderSharedTrackList` 一致（header 占 3 行：输入 + footer + divider）。
  - 非搜索但 `plListQuery != ""` 时头部追加过滤 chip：`searchFilterChip(query)`（复用现有函数），并显示清除提示 `library.clear_filter`。
  - 行窗口：`visibleWindow(a.listCursor, a.playlistListViewLen(), maxRows)`，逐行用 `playlistListAt(i)` 取真实歌单；空态：无歌单沿用 `playlist_empty`；过滤无结果用 `no_search_results` + `search_clear_hint` + `renderChip(actionClearFilter)`。
  - 输入模式（新建/重命名）与搜索互斥：搜索输入打开时 `inputMode == playlistInputNone`。
- `handlePlaylistListAction`：
  - `actionSearch`（`/`）：进入 `overlaySearch`（若此前未过滤，输入为空），`syncSearchInputWidth(innerW)`、`searchInput.Focus()`、`CursorEnd()`。
  - `actionClearFilter`：清空过滤与输入，恢复完整列表（光标定位到原选中歌单）。
  - 导航：使用 `playlistListViewLen()` 与 `trackPageSize()`（列表限幅），移动后 `syncPlaylistRowMarquee()`（其内部用 `playlistListCursor()`）。
  - `actionOpenPlaylist`：`currentPlaylist()` 已解析为真实歌单；打开前清空列表过滤（避免下一层 `searchInput` 带旧查询）。
  - `actionPlaylistRename` / `actionPlaylistDelete` / `actionPlaylistNew` 使用 `currentPlaylist()`；新建歌单成功后若在过滤中不强制清除，新歌单若匹配查询则显示。
- 搜索输入分发：
  - `handleSearchAction` 先判断 `playlistSearchScope()`（tracks 层），再判断新的 `playlistListSearchScope()`（`activeTab == tabPlaylist && depth == playlistDepthList`）。
  - 列表层搜索：`actionSearchPlay` → 关闭 `overlaySearch`、保留过滤、若 `playlistListViewLen() > 0` 直接打开选中歌单（等价于列表层 `actionOpenPlaylist`）；`actionSearchCancel` → 关闭并清空过滤；`nav.*` 操作 `listCursor`（显示索引）并同步 marquee；其余键 `forwardToInput(scopeInputSearch)`。
  - `forwardToInput(scopeInputSearch)`：列表层分支调用 `applyPlaylistListFilter()` 并 `syncPlaylistRowMarquee()`；不触碰 `applyFilter()`（Local 列表）。
  - `update.go` 的 `overlaySearch` 消息转发分支同样按 `playlistListSearchScope()` 分派。

## 键位与注册表

- `keymap.go`：
  - `actionSearch` 的 Scopes 追加 `scopePlaylistList`。
  - `scopePlaylistList` 增加条件绑定 `actionClearFilter`（`esc`，Enabled `a.playlistListFilterVisible()`，排在无条件 `actionCancel` 之前）。`validate()` 已允许条件绑定在无条件回退前共享键。
  - `shortSlots[scopePlaylistList]` 改为 `{actionHelp, actionOpenPlaylist, actionNavDown, actionNext, actionSearch, actionQuit}`（与其它列表一致）。
  - `keymap_display.go` 的 README 生成表自动包含新行；帮助浮层自动列出。
- `searchFilterVisible()` 在列表层返回 `plListQuery != ""`，使现有 `esc` 条件绑定生效；`clearSearchFilter`（共享引擎用）不需要改，列表层在 `handlePlaylistListAction` 内处理 `actionClearFilter`。

## 规格与文档

- `playlist-management` 新增 Requirement「歌单列表搜索」及场景（过滤、保留选中、打开、清除、空态、与曲目层独立、输入后 chip 可见）。
- `keybinding-system` 新增 Requirement「歌单列表层级搜索绑定」。
- README 生成表、`help.golden` 与彩色 profile help 快照刷新；CHANGELOG 记录。
