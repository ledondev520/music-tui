# Proposal: add-album-to-playlist

## Why

分组视图（专辑/艺术家）已支持 `I`/`H` 整组入队与 `P` 整组播放，但想把一整张专辑或某位艺术家的全部曲目加进歌单时，用户必须下钻后逐首 `Enter` → 添加到歌单，或先在列表中选择。成熟播放器（Navidrome/Spotify 的「Add album to playlist」）在专辑页直接提供加入歌单入口。分组视图的 `a`（`playlist.add_track`）当前在分组层未绑定（仅在曲目列表层绑定 `a`）。

## What Changes

- 分组视图作用域（`scopeGroup`）新增动作 `library.add_group_to_playlist` 绑定 `a`：打开现有「添加到歌单」浮层，以该分组（按分组视图顺序）的全部曲目 ID 为目标；选择已有歌单时按组内顺序追加组内全部曲目（跳过已在歌单的曲目），新建歌单（`N`）则创建并加入全部曲目。浮层导航、确认、创建与取消行为复用现有流程。
- 规格：`playlist-management` 新增「分组视图整组加入歌单」需求；`keybinding-system` 新增分组层 `a` 键位需求；README 功能表与键位表刷新。

## Capabilities

- `playlist-management`
- `keybinding-system`

## Impact

- `internal/tui/keymap.go`、`groups.go`（处理 `actionAddGroupToPlaylist` 打开浮层并携带组 ID 列表）、`keys_overlays.go`（添加到歌单浮层支持多曲目目标）、`actions_playlist.go`（多曲目加入命令）；新增 `group_add_to_playlist_test.go`。
