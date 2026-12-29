## Why

删除歌单确认浮层打开后，渲染与确认动作都重新读取 `a.currentPlaylist()`。浮层打开期间若有异步 `playlistsLoadedMsg` 到达（例如前一个操作触发的歌单刷新），`listCursor` 可能被夹紧到另一个歌单，导致确认浮层显示的歌曲名称与实际删除的目标不一致，确认后会删除错误的歌单。

## What Changes

- `OverlayState` 新增 `deletePlaylistID`；按 `d` 打开确认浮层时记录当前歌单 ID。
- `renderDeletePlaylistOverlay` 依据 `deletePlaylistID` 在 `a.playlists` 中查找歌单名称（找不到时不显示错误名称）；`handleDeletePlaylistAction` 的确认分支仅删除该 ID 对应的歌单，并跳过内置收藏歌单。
- 关闭确认浮层时清空 `deletePlaylistID`。
- 新增测试：确认浮层打开后列表刷新/光标变化，确认仍删除原目标，取消不删除；浮层仍显示打开时的歌单名称。
- 更新 `playlist-management` 规格，补充删除确认锁定目标歌单的场景。

## Capabilities

- `playlist-management`：删除歌单确认浮层锁定打开时的目标歌单，确认删除、显示名称与取消行为一致。

## Impact

- 文件：`internal/tui/state.go`、`internal/tui/keys_playlist.go`、`internal/tui/render_overlays.go`、`internal/tui/handlers_more_test.go`。
- 不受影响：收藏歌单保护、删除后列表刷新流程。
