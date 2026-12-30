# Design

## 状态与映射

- `QueueState` 追加：`qFiltered []int`（显示位置 → `a.ids` 真实下标；`nil` 表示未过滤）、`qQuery string`（已生效查询）。
- 过滤匹配：取 `a.tracks` 中曲目（不存在时显示 `queue_missing_track`，仅匹配缺失文案本身？——缺失项不参与匹配，除非查询为空），用 `strings.Contains(strings.ToLower(title+" "+artist), q)`；缺失曲目仅在无匹配时的过滤列表中不显示。
- 显示辅助：`queueViewLen()`、`queueIndexOf(pos)`、`queueIDAt(pos)`。`cursor` 在过滤时是显示位置，真实下标经 `queueIndexOf` 取得；未过滤时等价于 `a.ids[cursor]`。
- `applyQueueFilter`：查询为空 → 清空过滤并把光标还原到过滤前选中的真实项；非空 → 只保留匹配项；查询变化时把光标夹到有效范围（若先前选中的真实项仍匹配则跟随它）；`clampQueueCursor` 改为作用于显示长度。
- `clearQueueFilter`：清空查询与映射、清空共享 `searchInput` 并失焦、光标还原到过滤前选中项。
- 队列变更（`remove`、`clear`、`move`、消费 `popPlayableQueueID`、`play_selected`）后调用 `refreshQueueFilter()` 重算映射并夹紧光标；`queue.clear` 同时清空过滤与输入。

## 渲染

- `renderQueueOverlay`：
  - `searchActive := a.activeOvl == overlayQueue && a.activeOvl == overlaySearch`？不可同时；实现为 `a.queueSearchActive()` — 搜索输入打开时 `activeOvl == overlaySearch` 且打开前是队列浮层。为容纳该状态新增 `overlayQueueSearch`？复用 `overlaySearch` 会丢失队列浮层渲染。方案：新增独立浮层状态 `overlayQueueSearch`（`render.go` 分派到 `renderQueueOverlay`，`activeScopes` 把 `overlaySearch` 输入作用域放在最前，同时保留 `scopeOverlayQueue` 解析？输入作用域是模态的，只需 `scopeInputSearch` + `scopeGlobal`）。
  - 更简单：打开队列搜索时把 `activeOvl` 设为 `overlayQueueSearch`；渲染复用 `renderQueueOverlay`（检测该值渲染搜索头），`render.go` 和 `handleKey` 的 overlay 分派把它当作队列浮层；`activeScopes` 对 `overlayQueueSearch` 追加 `scopeInputSearch`，不追加 `scopeOverlayQueue`（输入态下只接受 `input` + 允许的全局动作）。
  - 搜索头：`syncSearchInputWidth(innerW)` + `iconSearch()+" "+a.searchInput.View()`（TrueColor/Ascii 直接写，其余 `ansiStyled`），下一行 `renderFooterChips(scopeInputSearch)`，再接 divider；非搜索但 `qQuery != ""` 时标题行追加 `searchFilterChip(qQuery)`；空态用 `no_search_results` + `search_clear_hint` + chip。
  - 行窗口：`renderScrollableOverlayLazy(titleRows, queueViewLen(), rowAt, hintRows, innerW)`，`rowAt(i)` 用 `queueIndexOf(i)` 取真实队列项；`ovlScrollRow` 随 `cursor` 显示位置滚动。

## 键位与输入

- `keymap.go`：`actionSearch` scopes 追加 `scopeOverlayQueue`；为 `scopeOverlayQueue` 增加条件 `actionClearFilter`（`esc`，Enabled `a.queueFilterVisible()`）置于 `actionQueueClose` 之前。
- `globalAction(actionSearch)`：`if a.activeOvl == overlayQueue { a.activeOvl = overlayQueueSearch; a.syncSearchInputWidth(a.overlayInnerW(idealOverlayW, minOverlayW)); Focus; CursorEnd; return cmd, true }`。
- `handleKey` 分派：`overlayQueueSearch` 顶层作用域为 `scopeInputSearch`，由 `handleSearchAction` 的 `queueSearchScope()` 分支处理：`actionSearchPlay` → 关闭搜索（`overlayQueue`），保留过滤，播放选中队列项并关闭浮层（调用队列的 `playSelectedQueueItem`，其以真实下标操作）；`actionSearchCancel` → 回到 `overlayQueue` 并 `clearQueueFilter()`；`nav.*` 移动显示光标；其余 `forwardToInput(scopeInputSearch)`。
- `forwardToInput(scopeInputSearch)` 与 `update.go` 的 `overlaySearch` 转发分支：`queueSearchScope()` 时调用 `applyQueueFilter()` 并不触碰本地/歌单过滤。
- `handleQueueAction`：`actionQueueClose/actionCancel` 时若过滤可见先清过滤（由条件绑定保证 Esc 走 clear_filter；显式 `close` 键同样先清过滤再关闭）。

## 文档

- 规格写 `playback-queue` 与 `keybinding-system`；README 生成键位表自动刷新；CHANGELOG。
