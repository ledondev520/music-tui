# Proposal: 新建歌单后聚焦新歌单并补齐创建命令测试

## Why
在歌单列表层用 `N` 新建歌单（以及通过“加入歌单”浮层内联新建）时，新歌单出现在列表末尾，但光标仍停在此前的行上，用户看不到刚创建的歌单；与复制歌单（光标定位到新副本，见 `playlist-management`「复制歌单」）和导入歌单（聚焦新歌单）的体验不一致。另外 `cmdCreatePlaylist` / `cmdCreatePlaylistAndAdd` / `cmdCreatePlaylistAndAddMany` 的 store 写入与错误分支缺少直接测试，创建流程若回归无法发现。

## What Changes
- `playlistsLoadedMsg` 增加可选 `focusPlaylistID`（已存在，重排/恢复使用）；`cmdCreatePlaylist` 成功后携带新歌单 ID，`Update` 已有聚焦逻辑会把光标定位到新建歌单（列表过滤生效时也映射到显示位置）。
- `cmdCreatePlaylistAndAdd` / `cmdCreatePlaylistAndAddMany` 同样携带新建歌单 ID 聚焦。
- `library-browsing`/`playlist-management` 规格：在 `playlist-management` 新增「新建歌单后聚焦新歌单」需求（列表层新建、浮层内联新建均聚焦；空名称不创建）。
- 测试：`internal/tui/actions_playlist_test.go` 补充新建歌单聚焦（含过滤生效）与内联新建聚焦、错误分支；`cmd/music-tui/main_test.go` 补充 `--create-playlist` 的空白/保留名/重名后缀已有覆盖之外的错误路径检查（如与其它模式互斥保持在 parse 测试）。

## Capabilities
- `playlist-management`：新建歌单后的光标定位与输入校验。

## Impact
- `internal/tui/actions_playlist.go`、`internal/tui/*_test.go`、`openspec/specs/playlist-management/spec.md`、`README.md`、`CHANGELOG.md`。

## Non-Goals
- 不改变歌单命名去重（数字后缀）策略。
- 不改变“加入歌单”浮层内联新建后的覆盖层关闭与曲目加入流程。
