# Design: playlist-favorites-filter

## 状态归属

- `PlaylistState` 新增 `plFavoritesOnly bool`（会话内），与本地曲库持久化的 `favoritesOnly` 完全独立。
- `applyPlaylistFilter` 统一处理搜索与仅收藏过滤：先按查询选索引（空查询取全部），再按 `favoriteSet` 保留已收藏曲目；二者都未启用时 `plFiltered` 为 nil（完整歌单）。
- 光标规则与现有歌单搜索一致：优先停留在原曲目（若仍可见），否则回到首行并夹紧。

## 键位与提示

- 注册表把 `library.only_favorites` 的 scopes 增加 `scopePlaylistTracks`；`playlist.list`、各浮层与输入作用域保持不变。
- 共享曲目列表的 `actionFavoritesOnly` 在 `tabLocal` 调 `toggleFavoritesOnly()`，在 `tabPlaylist` 调 `togglePlaylistFavoritesOnly()`；状态文案复用 `favorites_only_on/off`，头部标签复用 `favorites_only_chip`。
- `TrackListContext.ShowFavoritesChip` 在歌单曲目上下文同样为 true，渲染按当前上下文读取活动的仅收藏标记（`favoritesFilterActive()`）。

## 清除与刷新

- `clearPlaylistSearch` 同时清除 `plFavoritesOnly`，因此 `Esc`/`clear_filter`、离开歌单层级、打开另一歌单与歌单内容重排等既有清理路径一并覆盖。
- `favoritesSetLoadedMsg`、`favoriteChangedMsg`、`favoritesGroupChangedMsg` 在歌单曲目层级且 `plFavoritesOnly` 生效时重算过滤；`playlistTracksLoadedMsg` 与格式偏好切换在 `plSearchQuery` 非空或仅收藏生效时重算过滤。

## 备选方案

- 复用本地曲库的 `favoritesOnly` 开关：被否决——会相互污染本地视图且违背「歌单与本地筛选独立」现状。
- 持久化歌单仅收藏筛选：被否决——歌单层级状态在离开时即清空，持久化没有稳定语义。
