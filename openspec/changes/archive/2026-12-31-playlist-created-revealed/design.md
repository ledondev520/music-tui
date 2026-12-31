# Design: 新建歌单聚焦

## 关键决策
- 复用 `playlistsLoadedMsg.focusPlaylistID`：`Update` 在收到该消息后调用 `focusPlaylistInList` 并 `clampPlaylistCursor`，已处理列表过滤场景（`refreshPlaylistListFilter(prevPlID)` 先行，再映射到显示位置），无需新增状态字段。
- `cmdCreatePlaylist` 在 `CreatePlaylist` 成功后把 `pl.ID` 写入 `focusPlaylistID`；内联新建（`cmdCreatePlaylistAndAdd*`）同理。
- 仅在创建成功时聚焦；错误时保持原光标并走既有错误提示。

## 备选方案
- 在 `Update` 中按名称匹配新歌单：重名后缀使匹配脆弱，不采用。

## 跨文档
- `openspec/specs/playlist-management/spec.md` 通过 delta 新增需求；`README.md` 歌单功能行补充聚焦说明；`CHANGELOG.md` 记录。
