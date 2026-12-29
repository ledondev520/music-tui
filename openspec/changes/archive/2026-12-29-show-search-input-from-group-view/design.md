## Context

`globalAction` 的 `actionSearch` 仅设置 `activeOvl = overlaySearch` 并聚焦输入框。渲染层 `renderNormalBody` 在 `a.view != libraryViewTracks` 时调用 `renderGroupList`，不显示搜索输入框；只有用户输入首字符后 `forwardToInput` 里的 `syncSearchLibraryView(active)` 才切到 tracks。

## Decisions

- 在 `actionSearch` 打开搜索框时调用 `a.syncSearchLibraryView(true)`：保存 `prevView`（或 `searchDrilldown`）、切到 tracks、清空 `drilldown`，并 `syncRowMarquee` 让选中行文本对应即将展示的曲目列表？搜索未输入时 `filteredIdxs` 仍是当前下钻/全库过滤（`applyFilter` 在 `syncSearchLibraryView(true)` 里不会重算）；需要注意下钻时 `drilldown=nil` 后需要 `applyFilter()` 才能恢复全库列表。因此在 actionSearch 中先 `syncSearchLibraryView(true)`，若原先 `drilldown != nil` 则再 `applyFilter()` 并 `syncRowMarquee()`。
- 取消时 `handleSearchAction` 的 `actionSearchCancel` 已调用 `syncSearchLibraryView(false)`，会按暂存下钻/prevView 恢复。
