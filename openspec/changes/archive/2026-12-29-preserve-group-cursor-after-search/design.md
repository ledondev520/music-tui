## Context

`syncSearchLibraryView(false)` 在 `prevView != libraryViewTracks` 时执行 `a.view = a.prevView; a.prevView = libraryViewTracks; a.groupCursor = 0`。取消搜索时用户通常希望回到原分组。

## Decisions

- 删除 `a.groupCursor = 0`，保留进入搜索前的分组光标；若曲库变化导致分组数减少，`rebuildGroups` 已在重建时夹紧 `groupCursor`，读取路径 `activeGroups()` 也会惰性重建。
- 不改动搜索激活分支与其他视图切换路径。
