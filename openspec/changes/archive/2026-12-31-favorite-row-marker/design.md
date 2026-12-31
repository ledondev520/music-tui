# Design

- 缓存：`App.favoriteSet map[string]struct{}`（`FavoriteState` 或直接 App 字段），`favoriteSetReady bool`。`cmdLoadFavoritesSet()` 在 `a.st != nil` 时读 `a.st.GetPlaylistTracks(store.FavoritesPlaylistID)` 返回 `favoritesLoadedMsg{ids map}`；`Update` 收到后替换 `favoriteSet` 并 `favoriteSetReady = true`。`new_app.go` 启动时与 `ensureFavorites`/初始加载一起发起该命令（若已有 `cmdLoadPlaylists` 链），`favoriteChangedMsg`（`trackTitle != ""` 的显式切换 或 `cmdCheckFavorite`）收到后直接就地增删 `favoriteSet[msg.trackID]`（避免二次查询）并置 `favoriteSetReady = true`；`playlistTracksLoadedMsg` 的 `playlistID == store.FavoritesPlaylistID` 时重建集合；`libraryLoaded`/重扫后置 `favoriteSetReady=false` 并重新加载；`a.st == nil` 的测试 App 保持未加载。
- 行渲染：`renderSharedTrackList` 行循环中，在写 `icon` 之前先写 2 列偏好列：当 `a.favoriteSetReady` 时：若 `t.ID` 在 `favoriteSet` 写 `iconHeartFilled()+" "`（mauve 着色，TrueColor/Ascii 直写或 `ansiStyled(..., mauve, "", true)`，选中/播放行保持可读），否则写 `"  "`；未 Ready 时不写该列（完全兼容现有测试/golden）。`midAvail` 计算相应减 2（仅当 `favoriteSetReady` 时启用该列，即把 `favColW := 0; if a.favoriteSetReady { favColW = 2 }`，`midAvail -= favColW`）。这一列同样适用于 `writeRowPlainProfile` 路径？`renderSharedTrackList` 的行有两条路径（one-shot rows 直写 vs 通用组装）；需在两处都加，或仅加在通用路径并同步直写路径。检查 `render_tracklist_shared.go` 完整行渲染实现后决定。
- 规格与测试：`favorite_row_marker_test.go`：`favoriteSetReady=false` 时渲染无心形；加载集合后行首出现 `iconHeartFilled()` 且非收藏行无；`L` 切换后 `favoriteSet` 即时更新；歌单/Favorites 重载刷新。
- 注意：`width_test.go` 等使用 `testApp`（`favoriteSetReady=false`）不受影响；golden 使用 `newGoldenApp`（若 `st == nil` 未加载则不变）。

## Verification

- 新增测试 + 全套门禁 + golden（预期不变）+ `openspec validate --all --strict`。
