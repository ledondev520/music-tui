## Context

`keymap.go` 中 `nav.page_down`/`nav.page_up` 已绑定在曲目列表、分组、歌单列表、队列/帮助/信息/添加歌单浮层，但未包含 `scopeInputSearch` 与 `scopeInputAddTracks`。这两个输入作用域是模态的：`Resolve` 只匹配注册表中为该作用域声明的键，其余按键经 `forwardToInput` 进入 textinput。搜索结果由 `a.cursorPos`（`filteredIdxs` 过滤列表位置）表示，添加曲目结果由 `a.addCursor` 表示，结果行数分别为 `a.filteredLen()` 与 `len(a.addResults)`。

## Decisions

- 在 `keymap.go` 的 `actionNavPageDown` / `actionNavPageUp` 绑定中追加 `scopeInputSearch, scopeInputAddTracks`，与既有作用域复用同一按键定义。
- `handleSearchAction` 处理 `actionNavPageDown` / `actionNavPageUp`：光标按 `trackPageSize()` 移动并夹紧到 `[0, filteredLen-1]`，同时刷新 `mqRow`。
- `handleAddTracksAction` 处理同样两个动作：`addCursor` 按 `trackPageSize()` 移动并夹紧到 `[0, len(addResults)-1]`。
- 不新增 `g`/`G` 绑定，避免拦截输入文本。
