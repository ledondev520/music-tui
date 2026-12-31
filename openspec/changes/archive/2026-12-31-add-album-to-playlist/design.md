# Design

- 现有 `library.add_to_playlist`（`a`）只在 `scopeLocalTracks` 绑定，`playlist.add_track`（`a`）在歌单曲目层；分组视图作用域下 `a` 未被占用（`actionPlaylistAddTrack`/`actionAddToPlaylist` 均不在 `scopeGroup`）。因此把 `a` 的绑定扩展到 `scopeGroup` 对应的新动作 `library.add_group_to_playlist`（独立 ActionID，便于文案区分）。
- `App` 增加 `ovlTrackIDs []string`（多曲目目标）。`openAddToPlaylistOverlay(ids)`：设置 `ovlTrackIDs = ids`、`ovlTrackID = ids[0]`（兼容单曲逻辑/显示）、`activeOvl = overlayAddToPlaylist`、`ovlScrollRow = 0`、`ovlPlaylists = a.playlists`、`ovlPlCursor = 0`；`playlists` 为空时返回 `a.cmdLoadPlaylists()`。现有单曲调用改用 `openAddToPlaylistOverlay([]string{ct.ID})` 保持一致。
- 确认添加到已有歌单：`targets := a.ovlPickedTrackIDs()`（`ovlTrackIDs` 非空时返回其过滤后仍在曲库中的 ID；否则单曲 `ovlTrackID`/cursorTrack 回退）；`cmdAddTracksToPlaylist(pl.ID, targets)` 循环调用 `st.AddTrackToPlaylist(pl.ID, id, 0)`（追加尾部并跳过已存在——核对 `AddTrackToPlaylist` 去重语义），刷新手 playlist tracks 计数并返回 `playlistTracksLoadedMsg` 或 `playlistsLoadedMsg`（核对现有 `cmdAddTrackToPlaylist` 返回消息种类以保持一致，尤其歌单列表计数刷新）。状态栏提示：单曲保持 `playlist_added`，多曲目使用新键 `playlist_group_added`（"Added %d tracks to %s" / "已将 %d 首曲目加入 %s"）。
- 新建：`N` 记录 `ovlNewTrackIDs`（或复用 `ovlTrackIDs`）；`actionCreateAndAdd` 调 `cmdCreatePlaylistAndAddMany(name, ids)`：创建歌单后按顺序添加所有 ids，返回 `playlistsLoadedMsg{successMsg: fmt.Sprintf(T("playlist_created_added"), name)}`。核对 `cmdCreatePlaylistAndAdd` 现有实现。
- 取消/关闭浮层时清空 `ovlTrackIDs`/`ovlTrackID`（`closeOverlay` 或各处理点）。
- i18n：`action_add_group_to_playlist` = "Add group to playlist" / "整组加入歌单"；`playlist_group_added` 新增。帮助 golden/README 刷新；README 功能表「浏览视图」补 `a` 整组加入歌单。

## Verification

- 新增 `internal/tui/group_add_to_playlist_test.go`：分组按 `a` 打开浮层且 `ovlTrackIDs` 为组内全部 ID；确认已有歌单后整组按序追加、重复跳过；`N` 新建歌单并加入整组；空分组无操作；键位解析（`scopeGroup` 下 `a` 为 `library.add_group_to_playlist`，本地曲目层仍为 `library.add_to_playlist`）；README 表项。
- 全套门禁。
