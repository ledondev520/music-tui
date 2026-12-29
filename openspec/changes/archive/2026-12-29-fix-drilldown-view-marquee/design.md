## Context

`setLibraryView(libraryViewTracks)`：下钻态下 `a.view` 已是 `libraryViewTracks`，函数先清 `drilldown`、`applyFilter()`，随后命中 `a.view == v` 提前返回，漏掉 `syncRowMarquee()`。其他两个视图（2/3）会改变 `a.view` 并执行 `syncRowMarquee()`，不受影响。

## Decisions

- 在清除下钻的分支里立即调用 `a.syncRowMarquee()`（此时 `applyFilter` 已重建过滤结果与光标），保证任何目标视图下都刷新选中行滚动文本；`view` 变化路径重复调用一次无副作用。
- 不改动 `setLibraryView` 的视图切换语义与光标保留逻辑。
