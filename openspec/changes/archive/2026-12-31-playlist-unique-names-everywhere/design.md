# Design: 统一唯一命名

## 关键决策
- **TUI 使用 `CreateUniquePlaylist`**：该函数已实现 trim、空名拒绝、`favorites` 保留名拒绝与 ` (2)`/` (3)` 后缀，与 CLI `--create-playlist` 行为一致；`cmdCreatePlaylist` 成功后仍携带 `focusPlaylistID`。成功提示使用返回的实际歌单名（带后缀）。
- **`CreatePlaylistFromTrackIDs` / `ImportPlaylist` 保留名**：调用 `uniquePlaylistName` 前先判断 `strings.EqualFold(name, FavoritesPlaylistID)`，若为保留名则以 `name + " (2)"` 作为起始唯一名，避免与内置收藏同名冲突。
- **`CreatePlaylist` 本身**：在 store 层拒绝仅空白名称作为防御（返回错误），其他调用者均已传唯一名称。

## 备选方案
- 在 TUI 层拦截重名并提示错误：与 CLI 自动后缀策略不一致且用户需重复输入，不采用。

## 跨文档
- 规格 delta 更新 `playlist-management` 与 `cli-launcher`；`README.md` 歌单功能行补充新建自动后缀；`CHANGELOG.md` 记录。
