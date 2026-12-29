## Why

`internal/tui` 中歌单曲目命令 `cmdMoveTrack`、`cmdInsertTrackAt`、`cmdRemoveTrackFromPlaylist` 覆盖率仅 12.5%，`handlePlaylistKey` / `handlePlaylistListKey` / `handlePlaylistTracksKey` 为 0%。这些命令驱动生产中的排序、撤销与移除流程，目前只有 store 层测试，缺少 TUI 消息封装与 nil store 分支验证。

## What Changes

- 在 `internal/tui/actions_playlist_test.go` 追加：
  - `cmdMoveTrack` / `cmdInsertTrackAt` / `cmdRemoveTrackFromPlaylist` 的持久化往返与 `playlistTracksLoadedMsg` 内容（tracks、count、err）；
  - 这三个命令与 `cmdLoadPlaylists` 在 `st == nil` 时安全返回空消息。
- 在 `internal/tui/handlers_more_test.go` 追加 `handlePlaylistKey`、`handlePlaylistListKey`、`handlePlaylistTracksKey` 的键位入口冒烟（导航与 Esc 返回上一层级）。
- 不改生产代码。

## Impact

- 能力：`playlist-management` 契约不变；`skip_specs: true`。
- 文件：`internal/tui/actions_playlist_test.go`、`internal/tui/handlers_more_test.go`。
