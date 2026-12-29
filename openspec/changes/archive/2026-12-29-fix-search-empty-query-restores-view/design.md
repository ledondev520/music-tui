## Context

`syncSearchLibraryView(active bool)` 同时承担两种职责：进入搜索时记住 `prevView` / `searchDrilldown` 并切到平铺曲目视图；离开搜索时恢复它们。`forwardToInput` 在每次键入后按 `query != ""` 调用它，导致清空查询即触发恢复。`actionSearchCancel`、`clearSearchFilter` 与 `groups.go` 的 `Esc` 分支在真正结束搜索时另有显式 `syncSearchLibraryView(false)` 调用。

## Decisions

- 在 `keys.go` 的 `forwardToInput` 中只保留「进入搜索」通知：`if strings.TrimSpace(a.searchInput.Value()) != "" { a.syncSearchLibraryView(true) }`。查询为空时不调用 `syncSearchLibraryView(false)`。
- 该行为与 `syncSearchLibraryView(true)` 的幂等性一致：查询从空变为非空时记录 `prevView`/`searchDrilldown`（保留第一次进入时的原视图，不被后续按键覆盖）。
- 备选：给 `syncSearchLibraryView` 增加 `restore bool` 参数或拆成 `enterSearchView`/`leaveSearchView`。保留现有签名可避免改动既有单测（`TestSyncSearchLibraryView`、`TestSearchForcesTracksThenRestoresView` 直接调用它），把恢复决定留在调用点，最小改动。
- 测试：在分组视图打开搜索、键入后清空查询，断言 `activeOvl == overlaySearch`、`view == libraryViewTracks`、输入行与 footer 可见；再按 `Esc` 恢复 Albums 与光标。下钻场景同样覆盖清空查询后仍保持搜索态、`Esc` 后恢复下钻。
