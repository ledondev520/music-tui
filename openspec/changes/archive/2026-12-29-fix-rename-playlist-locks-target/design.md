## Context

`actionPlaylistRename` 设置 `inputMode = playlistInputRename` 并预填 `nameInput`；提交分支直接 `a.currentPlaylist()`。

## Decisions

- 新增 `PlaylistState.renamePlaylistID string`，在 `actionPlaylistRename` 成功进入输入态时赋值。
- 新增 `App.renameTargetPlaylist() store.Playlist`：非空 ID 用 `playlistByID`；为空或找不到时回退 `currentPlaylist()`。
- 提交/cancel 分支清空 `renamePlaylistID`；`actionPlaylistNew` 进入创建模式时也清空。
- 备选：在 playlistsLoadedMsg 中保持 listCursor 不变——加载结果可能缩短列表必须夹紧，锁定目标更可靠。

## Risks / Trade-offs

- 无。
