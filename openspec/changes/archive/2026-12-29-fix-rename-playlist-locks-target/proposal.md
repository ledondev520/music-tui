## Why

歌单重命名输入态打开后，提交动作 `handleNameInputAction` 通过 `a.currentPlaylist()` 读取当前光标所在歌单。输入期间若有异步 `playlistsLoadedMsg` 到达（例如收藏变化的列表刷新）并夹紧或移动了 `listCursor`，提交会重命名错误的歌单，或把输入的名称写到另一个歌单上。

## What Changes

- `PlaylistState` 新增 `renamePlaylistID`：按 `F2` 进入重命名输入态时记录目标歌单 ID。
- 重命名提交按 `renamePlaylistID` 查找目标歌单（缺失时回退 `currentPlaylist()` 保持测试兼容）；创建流程开始时清空该 ID，提交/取消后清空。
- 新增测试：打开重命名输入后列表刷新使光标指向另一歌单，提交仍只重命名原歌单。
- 更新 `playlist-management` 规格「歌单重命名」，补充重命名目标锁定场景。

## Capabilities

- `playlist-management`：歌单重命名输入态锁定打开时的目标歌单，列表刷新不影响重命名对象。

## Impact

- 文件：`internal/tui/state.go`、`internal/tui/keys_playlist.go`、`internal/tui/handlers_more_test.go`。
- 不受影响：新建歌单流程、重命名持久化与列表刷新。
