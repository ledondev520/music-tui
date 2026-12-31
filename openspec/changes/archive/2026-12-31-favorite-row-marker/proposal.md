# Proposal: favorite-row-marker

## Why

收藏操作（`L` / `library.like`）已经在状态栏和播放器给出瞬时反馈，最近/最常播放浮层里也能按 `L` 收藏，但曲目列表行本身不显示该曲目是否已收藏：用户无从知道列表里哪首已经在 Favorites 中，也无法在按 `L` 后立即从行上确认。成熟播放器（Apple Music、Spotify、cmus）会在列表行上以心形/星标标记已收藏曲目。本仓库已有 `iconHeartFilled`/`iconHeartEmpty` 图标，把心形标记加到曲目列表行首图标列（当前为播放状态图标/序号所在处）即可低成本补齐。

## What Changes

- 在本地曲库、歌单曲目列表（共用 `renderSharedTrackList`）的每行左侧图标列，当该曲目在 Favorites 歌单中时渲染一个收藏标记（`iconHeartFilled()`，着色 mauve），否则保持既有图标布局不变；`plTrackIDSet` 缓存式收藏集合（新增 `favoriteIDs map[string]struct{}` 缓存，加载 Favorites 成员关系后按 ID 查询，O(1) 每行），避免每帧 SQL。
- 新增 `App.favoriteSet` 缓存（`map[string]struct{}`、`favoriteSetLoaded bool`），在 `cmdLoadFavoritesSet`（`a.st.GetPlaylistTracks(FavoritesPlaylistID)`）加载/刷新；`favoriteChangedMsg`（收藏切换完成）与 `playlistTracksLoadedMsg`（Favorites 列表变化）及重扫/启动后置脏重载；渲染时未加载则不显示标记。
- 行布局：既有的 `icon` 列前加 1 列心形标记？更稳妥：把心形作为独立 2 列前缀（`iconHeartFilled()+" "` 或 `"  "`），仅当该列表有可用缓存时才启用，使未启用时输出字节不变（golden 无变化）。实现时保持窄宽度裁剪与列宽计算一致。
- 规格：`library-browsing` 新增「曲目列表收藏标记」需求；README 功能表补充；新增测试。

## Capabilities

- `library-browsing`

## Impact

- `internal/tui/state.go`、`render_cache.go`/`actions_playlist.go`（收藏集合缓存与命令）、`update.go`（消息处理刷新）、`render_tracklist_shared.go`（行渲染标记）、`new_app.go`（启动加载）。
- 新增 `favorite_row_marker_test.go`；golden 若有变化按流程刷新。
