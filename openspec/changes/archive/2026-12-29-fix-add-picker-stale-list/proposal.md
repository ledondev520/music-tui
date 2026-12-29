## Why

在 Local 列表按 `a` 打开「添加到歌单」浮层时，`localTrackListCtx.OnExtraKeys` 会把 `a.playlists` 当时的内容复制给 `a.ovlPlaylists`。存在两类陈旧显示问题：

- 应用启动后尚未加载歌单（`a.playlists` 为空）时按 `a`：浮层先显示空列表并发起 `cmdLoadPlaylists`；`playlistsLoadedMsg` 到达后只更新 `a.playlists`，浮层里的 `ovlPlaylists` 仍为空，用户无法选择任何歌单，必须关闭重开；
- 歌单在外部数据变化后浮层缓存不与最新 `a.playlists` 同步（例如浮层打开期间完成加载）。

此外，浮层内选择歌单时会重新读取 `a.cursorTrack()` 而不是打开浮层时锁定的曲目，若期间列表光标因刷新变化，会加到另一首曲目。

## What Changes

- `playlistsLoadedMsg` 在更新 `a.playlists` 后，若「添加到歌单」浮层正打开则同步 `a.ovlPlaylists` 并按需夹紧 `a.ovlPlCursor`（同步滚动位置）。
- `OverlayState` 新增 `ovlTrackID`：打开浮层与 `playlist.new` 时记录目标曲目 ID；确认添加与新建流程都按该 ID 查找曲目，缺失时关闭浮层不执行操作。
- 新增测试：歌单尚未加载时打开浮层，加载完成后浮层列表可选并成功添加；浮层打开后光标移动到其他曲目仍添加打开时锁定的曲目。
- 更新 `playlist-management` 规格，补充浮层列表加载同步与目标曲目锁定的场景。

## Capabilities

- `playlist-management`：「添加到歌单」浮层在歌单加载完成后自动反映最新列表，且始终作用于打开浮层时选中的曲目。

## Impact

- 文件：`internal/tui/state.go`、`internal/tui/context_local.go`、`internal/tui/keys_playlist.go`、`internal/tui/update.go`、`internal/tui/phase4_test.go`（或新测试）。
- 不受影响：歌单数据写入、浮层键位、已有缓存列表打开路径。
