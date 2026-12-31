# Proposal: 所有新建歌单入口统一保证名称唯一并拒绝保留名

## Why
上一轮已让重命名拒绝重名与保留名，但其他创建入口不一致：TUI 歌单列表 `N` 新建与「加入歌单」浮层内联新建调用 `Store.CreatePlaylist`，允许重名和 `favorites`；`ImportPlaylist` / `CreatePlaylistFromTrackIDs` 只追加数字后缀，仍可能在 `favorites` 未被 `EnsureFavorites` 创建时造出名为 `favorites` 的用户歌单，随后 `GetPlaylists` 会把两行都按内置收藏排序且 `favorites` 的 ID 解析产生歧义。成熟应用在所有创建入口使用同一命名规则，避免同名歧义。

## What Changes
- `Store.CreatePlaylist` 去除首尾空白后拒绝空名称；其他入口（`CreateUniquePlaylist`、`CreatePlaylistFromTrackIDs`、`ImportPlaylist`、`DuplicatePlaylistNamed` 等）本就在调用前保证唯一名。TUI 的 `cmdCreatePlaylist` / `cmdCreatePlaylistAndAdd` / `cmdCreatePlaylistAndAddMany` 改用 `CreateUniquePlaylist`（同名追加 ` (2)` / ` (3)` 后缀，拒绝保留名 `favorites` 不区分大小写）。
- `CreatePlaylistFromTrackIDs` 与 `ImportPlaylist` 对保留名 `favorites`（不区分大小写）改用唯一后缀 `favorites (2)` 命名（避免与内置收藏同名），空名称继续报错；`CreateUniquePlaylist` 已拒绝保留名。
- `cmd/music-tui` 的 `--save-queue-playlist`、`--merge-playlist` 新建目标、`--import-all-playlists`、`--import-playlist` 使用这些 store 方法后自动获得唯一命名。
- 规格：`playlist-management` 新增「新建歌单唯一命名」；`cli-launcher` 补充 `--import-playlist` 保留名处理与 `--save-queue-playlist` 重名后缀说明。

## Capabilities
- `playlist-management`：创建入口命名唯一性与保留名拒绝。
- `cli-launcher`：导入与队列保存命令的命名规则。

## Impact
- `internal/tui/actions_playlist.go`、`internal/store/playlist.go`、测试、`README.md`、`CHANGELOG.md`。

## Non-Goals
- 不改变复制歌单的 `(copy)` 命名族。
- 不改变已存在歌单的名称（不迁移历史重名）。
