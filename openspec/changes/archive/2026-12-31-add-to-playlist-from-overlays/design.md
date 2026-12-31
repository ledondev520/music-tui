# Design

- `keymap.go` 中 `actionAddToPlaylist`（`library.add_to_playlist`，物理键 `a`）的 scopes 追加 `scopeOverlayQueue`、`scopeOverlayRecent`、`scopeOverlayTopPlayed`。核对：三个浮层当前均未绑定 `a`；分组视图的 `a` 仍是独立的 `library.add_group_to_playlist`，不受影响。
- `handleQueueAction`：`case actionAddToPlaylist` 取 `a.queueIDAt(a.cursor)`（过滤态返回显示行的真实队列 ID）；为空或 `findTrackByID(id) == nil` 时显示 `queue_missing_track` 并返回，否则 `return a.openAddToPlaylistOverlay([]string{id})`。
- `handleRecentAction`：`idx := a.recentIndexOf(a.recentCursor)`；`idx < 0` 或曲目不在曲库时返回 nil；否则 `openAddToPlaylistOverlay([]string{t.ID})`。
- `handleTopPlayedAction`：同样的 `topPlayedIndexOf` / `tpEntries[idx].Track` 逻辑。
- `openAddToPlaylistOverlay` 已支持单曲（`ovlTrackID = ids[0]`、`ovlTrackIDs = nil`）与多曲目目标；确认/新建/取消复用现有 `handleAddToPlaylistAction`，状态栏提示沿用 `playlist_added` / `playlist_group_added` 之外的单曲文案。无需新增 i18n 键。
- `closeOverlay` 关闭添加到歌单浮层后回到普通视图（与从本地列表打开时一致），不恢复底层浮层；行为与现有 `overlayBeforeHelp` 机制无关。
- README 生成键位表与帮助浮层按 scope 自动列出新行；刷新 golden。

## Verification

- 新增 `internal/tui/overlay_add_to_playlist_test.go`：三个浮层 `a` 键位解析；队列浮层打开浮层并以选中条目（含过滤态）为目标；确认后写入歌单；缺失曲目提示且不打开；最近/最常浮层代理目标与新建歌单；取消不修改歌单；footer 槽位不变。
- 全套门禁 + `openspec validate --all --strict`。
