## 1. 状态与过滤辅助

- [x] 1.1 `state.go`/`model.go`: `rFiltered`/`rQuery`/`overlayRecentSearch`；`recent.go`: 显示映射、`applyRecentFilter`/`refreshRecentFilter`/`clearRecentFilter`/`recentFilterVisible`/`recentSearchScope`，`clampRecentCursor`/`recentCursorTrack`/`handleRecentAction` 经映射。
- [x] 1.2 `recentLoadedMsg` 刷新过滤；`replay.clear` 清过滤；`replay.open` 写回查询。

## 2. 键位与输入

- [x] 2.1 `keymap.go`: `library.search` → `scopeOverlayRecent`、条件 `library.clear_filter`、activeScopes；`keys.go` `globalAction(actionSearch)`、`forwardToInput`；`keys_search.go` `handleRecentSearchAction` 与 scope 判定修复；`update.go` 转发；`render.go` 分派。

## 3. 渲染

- [x] 3.1 `render_overlays.go` `renderRecentOverlay`: 搜索头、过滤 chip、空态、显示窗口、真实序号与时间列映射。

## 4. 测试与文档

- [x] 4.1 `recent_search_test.go`（过滤、导航、播放/入队/收藏映射、Esc 级联与 chip、空态、清空、重开保留、Ascii、歌单 Tab 上队列搜索回归）；README 生成表与 golden 刷新；CHANGELOG；归档与门禁。
