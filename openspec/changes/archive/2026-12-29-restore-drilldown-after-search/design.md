## Context

下钻时 `a.view == libraryViewTracks` 且 `a.drilldown != nil`；`syncSearchLibraryView(true)` 保存 `prevView`（此时为 tracks）并清空 `drilldown`。取消时 `prevView == libraryViewTracks`，因此只恢复平铺完整列表。

## Decisions

- 在 `LibraryState` 增加 `searchDrilldown *groupRef` 暂存下钻。
- `syncSearchLibraryView(true)`：若 `a.drilldown != nil` 则保存到 `searchDrilldown`，再清空 `drilldown`。
- `syncSearchLibraryView(false)`：若 `searchDrilldown != nil`，恢复 `a.drilldown`、置 `a.view = libraryViewTracks`、`a.prevView = libraryViewTracks`，调用 `applyFilter()` + `syncRowMarquee()` 重建下钻过滤结果；否则按原逻辑恢复 `prevView` 与分组光标。
- `setLibraryView` 主动切视图时丢弃暂存的 `searchDrilldown`。
