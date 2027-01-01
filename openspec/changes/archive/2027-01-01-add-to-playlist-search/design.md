# Design: add-to-playlist-search

## 状态与视图

- `OverlayState` 新增 `ovlPlFiltered []int`（指向 `ovlPlaylists` 的真实下标，nil 表示未过滤）与 `ovlPlQuery string`。
- 过滤结果通过派生访问器生效：`ovlPlaylistViewLen()`、`ovlPlaylistAt(pos)`、`ovlPlaylistIndexOf(pos)`；渲染、导航与确认统一使用这些访问器，`ovlPlCursor` 是显示行下标。
- 复用 `playlistNameMatches`（与歌单列表搜索、设置名称过滤同一语义）。

## 输入模式

- 新增 overlay 值 `overlayAddToPlaylistSearch`，与队列/最近播放/最常播放等浮层搜索一致：在 `globalAction(actionSearch)` 中仅当 `activeOvl == overlayAddToPlaylist` 且未处于新建态时进入；`activeScopes` 返回 `scopeInputSearch`，`handleSearchAction` 路由到 `handleAddToPlaylistSearchAction`，`applySearchInputValue`/`update` 的文本输入分发同步处理。
- 新建流程优先级最高：`overlayCreating` 时 `activeScopes` 与渲染均按新建态处理。
- 关闭浮层（`closeOverlay`）清除 `ovlPlQuery`/`ovlPlFiltered` 并在输入态时恢复 `activeOvl`；`overlayHelp` 关闭后通过 `overlayBeforeHelp` 回到搜索态或普通态。

## 备选方案

- 独立 `textinput.Model`：被否决——共享输入框已覆盖所有浮层搜索并带搜索历史回填；搜索历史回填在浮层中同样可用。
- 在渲染层临时过滤而不保存下标：被否决——导航与确认需要稳定的真实下标映射，且需在歌单刷新后保持选中项。
