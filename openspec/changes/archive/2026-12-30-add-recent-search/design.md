# Design

## 状态与映射

- `RecentState` 追加 `rFiltered []int`（显示位置 → `recentTracks` 真实下标；nil 表示未过滤）与 `rQuery string`。
- `renderScrollableOverlayLazy` 的 `total` 改为 `recentViewLen()`；`rowAt(i)` 通过 `recentIndexOf(i)` 取真实条目（序号列显示真实序号 `realIdx+1`，时间列取 `recentTimes[realIdx]`，播放中标记按真实曲目判断，选中判断用显示位置 `i == recentCursor`）。
- 过滤匹配复用队列过滤的写法：`strings.Contains(strings.ToLower(title+" "+artist), q)`；空时间不参与匹配。
- `recentLoadedMsg` 到达后调用 `refreshRecentFilter()` 重算映射并夹紧光标；`replay.clear` 同步清空 `rFiltered`、`rQuery` 与共享输入框；重新打开浮层时若 `rQuery != ""` 把查询写回输入框并刷新映射。
- `recentCursorTrack()` 与 `handleRecentAction` 的播放/入队/收藏均经 `recentIndexOf(recentCursor)` 取真实条目，保证过滤态下操作对象正确。

## 搜索输入与作用域

- 新增 `overlayRecentSearch`（`activeOvl` 在最近播放浮层按 `/` 后进入）。`activeScopes` 把 `overlayRecentSearch` 与 `overlaySearch`、`overlayQueueSearch` 一样映射到 `scopeInputSearch`；`render.go` 与 `renderUnclippedWidthSafe` 把 `overlayRecentSearch` 分派给 `renderRecentOverlay`（其中以 `activeOvl == overlayRecentSearch` 渲染搜索头）。
- `handleSearchAction` 顺序：歌单曲目 → 歌单列表 → 队列 → 最近播放 → Local。歌单两个 scope 判定追加 `activeOvl == overlaySearch`，队列/最近播放按各自浮层搜索状态判定：修复在歌单 Tab 上打开队列/最近播放搜索被误路由的问题。
- 键位：`actionSearch` scopes 追加 `scopeOverlayRecent`；`scopeOverlayRecent` 增加条件 `actionClearFilter`（`esc`，Enabled `recentFilterVisible()`）置于 `actionReplayClose` 之前。
- `forwardToInput(scopeInputSearch)` 与 `update.go` 的 `overlaySearch/overlayQueueSearch/overlayRecentSearch` 转发分支识别 `recentSearchScope()`，只调用 `applyRecentFilter()` + `keepRecentCursorVisible()`。

## 渲染

- 搜索头与队列浮层搜索头同构：`iconSearch()+" "+input.View()`（TrueColor 直接写并关闭 SGR，Ascii 纯文本，其他 profile 走 `ansiStyled`），下一行 `renderFooterChips(scopeInputSearch)`，再接 divider。
- 关闭输入但 `rQuery != ""` 时标题行追加 `searchFilterChip(rQuery)`。
- `len(recentTracks) == 0` → 现有 `recent_empty`；有历史但 `recentViewLen() == 0` → `no_search_results` + `search_clear_hint` + `renderChip(actionClearFilter)`。
- 时间列宽度只统计可见显示行，窄终端仍按既有规则整列隐藏。

## 文档

- 行为写 `playback-history`（新增「最近播放浮层搜索」需求）与 `keybinding-system`（新增「最近播放浮层搜索绑定」需求）；README 生成键位表与帮助浮层自动更新；CHANGELOG。
