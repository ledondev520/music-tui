# Proposal: add-playlist-list-reorder

## Why

歌单列表目前只能按创建时间排列，无法按个人习惯调整顺序。成熟音乐管理器（foobar2000 歌单标签、MusicBee、Strawberry）都允许用户手动排列列表顺序并持久化。为歌单列表增加 `J` / `K` 上移下移，内置收藏歌单固定在首位且不可移动，顺序写入数据库并在重启后保持。

## What Changes

- 存储：迁移 v7 为 `playlists` 表增加 `position INTEGER NOT NULL DEFAULT 0`；旧数据 position 均为 0，排序回退到 `created_at`、`rowid`，与既有顺序一致，无需数据迁移。`GetPlaylists` 按「收藏首位 → position 升序 → created_at 升序 → rowid 升序」返回；`CreatePlaylist` 追加到 position 最大值之后。
- 新增 `Store.MovePlaylist(id, delta)`：在收藏之外的歌单序列中交换相邻位置并重写连续 position（0..n-1），首项上移、末项下移、收藏歌单与未知 ID 均无效果。
- TUI：歌单列表层绑定 `J`（`playlist.list_move_down`）与 `K`（`playlist.list_move_up`），触发后重载歌单列表并保持光标跟随被移动的歌单；列表过滤生效时操作真实歌单且光标保持在过滤结果内；收藏歌单不响应移动键。
- 帮助浮层、README 键位表由注册表重新生成。
- 规格：`playlist-management` 修改「歌单列表顺序稳定」需求；`keybinding-system` 新增「歌单列表移动键位」需求。

### Non-Goals

- 不支持收藏歌单移动或取消置顶；不支持歌单嵌套/分组。
- 不改变歌单内曲目移动、重命名、删除与搜索行为。
- 不修改版本号。

## Capabilities

### Modified Capabilities

- `playlist-management`: 歌单列表手动顺序与持久化。
- `keybinding-system`: 歌单列表 `J`/`K` 绑定。

## Impact

- `internal/store/db.go`: 迁移 v7；`internal/store/playlist.go`: `CreatePlaylist` 写 position、`GetPlaylists` 排序、`MovePlaylist`。
- `internal/tui/actions_playlist.go`: `cmdMovePlaylist`；`internal/tui/keys_playlist.go`: 列表层处理；`internal/tui/model.go`: `playlistsLoadedMsg.focusPlaylistID`；`internal/tui/update.go`: 光标跟随。
- `internal/tui/keymap.go` / `i18n.go`；`README.md` / golden / `CHANGELOG.md`。
- 测试：`internal/store/playlist_test.go`、`internal/tui/playlist_list_reorder_test.go`。
