# 设计

## 状态与持久化

- `store.KeyFavoritesOnly = "favorites_only"`，值 `ValFavoritesOnlyYes = "1"` / `ValFavoritesOnlyNo = "0"`。
- `LibraryState.favoritesOnly bool`；`restoredPrefs.favoritesOnly` 在 `restorePreferencesMap` 中解析 `settings[store.KeyFavoritesOnly] == store.ValFavoritesOnlyYes`；`NewApp` 赋给 `LibraryState`。
- `setFavoritesOnly(on bool, persist bool)`：更新字段、需要时 `saveSetting`、置 `groupsDirty = true`、`applyFilter()`、`syncRowMarquee()`。

## 过滤

- `applyFilter` 在搜索/格式偏好/下钻结果后追加 `a.applyFavoritesOnlyIndices(idxs)`：开启时仅保留 `favoriteSet` 中的 ID（集合未加载时视为空）；`lastQuery` 与光标规则不变（结果为空时 `cursorPos=0`，越界收敛）。
- `rebuildGroups` 在 `applyFormatPreference` 结果上追加 `a.filterFavoriteTracks(preferred)`；组缓存脏标记新增 `groupsFavOnly bool`，在 `applyFilter` 中与 `favoritesOnly` 不一致时置 `groupsDirty = true`，`rebuildGroups` 记录当前值。
- `searchFilterVisible()` 在本地曲库列表作用域下同时检查 `favoritesOnly`，使 `Esc` 先解析为 `library.clear_filter`；`clearSearchFilter` 与分组视图 `Esc` 分支在清除搜索后若 `favoritesOnly` 为真则关闭并持久化 `0`。
- `update.go`：`favoritesSetLoadedMsg`、`favoriteChangedMsg`、`favoritesGroupChangedMsg` 在处理后若 `favoritesOnly` 为真则置 `groupsDirty` 并 `applyFilter()` + `syncRowMarquee()`。

## 键位与提示

- `actionFavoritesOnly ActionID = "library.only_favorites"`，绑定 `F`（未占用，非 forbiddenKeys），作用域 `scopeLocalTracks`、`scopeLocalGroups`、`scopeGroup`，`groupObject`，优先级 50。
- 处理入口在 `handleSharedTrackListAction` 的 `case actionFavoritesOnly`（分组视图未命中时同样落入该入口）；`F` 在歌单作用域不可解析。
- i18n 新增 `hint_favorites_only`、`action_favorites_only`、`favorites_only_chip`、`favorites_only_on`、`favorites_only_off`。
- 曲目列表头部（`renderSharedTrackList`，仅本地上下文：`TrackListContext.ShowFavoritesChip`）与分组头部（`renderGroupList` 两处标题构造）在开启时追加 `favorites_only_chip` 小标签。

## 文档职责

- 行为契约：`openspec/specs/library-browsing/spec.md`、`openspec/specs/keybinding-system/spec.md`。
- 用户文档：`README.md`（功能表与生成键位表）。
- 变更记录：`CHANGELOG.md`。
