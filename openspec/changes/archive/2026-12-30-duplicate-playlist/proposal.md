# Proposal: duplicate-playlist

## Why

整理歌单时常想基于已有歌单做变体（去掉几首、调整顺序），现在只能新建后手动逐个添加曲目。成熟音乐管理器（MusicBee、foobar2000、Strawberry）都提供歌单复制。为歌单列表增加 `y`（`playlist.duplicate`）：复制选中歌单及其全部有效曲目与顺序，生成新歌单并聚焦到它。

## What Changes

- 存储：`Store.DuplicatePlaylist(id)` 在事务内读取源歌单名称与按 position 排序的有效曲目 ID（仅曲库中仍存在的曲目，与计数口径一致），生成不重名的副本名称：`<name> (copy)`，若已存在则依次尝试 `(copy 2)`、`(copy 3)`…；创建新歌单并按原顺序写入连续 position 的成员行；返回新歌单。未知歌单 ID 返回错误。允许复制收藏歌单（副本为普通歌单）。
- TUI：歌单列表层绑定 `y`（`playlist.duplicate`），触发后调用 `cmdDuplicatePlaylist`，重载列表并把光标定位到新副本，状态栏显示本地化成功提示（`Duplicated as %s` / `已复制为 %s`）。空歌单列表或无效光标无操作。
- 帮助浮层与 README 键位表由注册表重新生成。
- 规格：`playlist-management` 新增「复制歌单」需求；`keybinding-system` 新增「歌单列表复制键位」需求。

### Non-Goals

- 不复制播放历史/统计；不持久化撤销记录；不支持跨歌单批量复制。
- 不改变 `playlist.new`（`N`）、重命名、删除、移动键位。
- 不修改版本号。

## Capabilities

### Modified Capabilities

- `playlist-management`: 歌单复制与重名后缀。
- `keybinding-system`: 歌单列表 `y` 绑定。

## Impact

- `internal/store/playlist.go`: `DuplicatePlaylist`；`internal/tui/actions_playlist.go`: `cmdDuplicatePlaylist`；`internal/tui/keys_playlist.go`: `actionPlaylistDuplicate`；`internal/tui/keymap.go` / `i18n.go`；`README.md`、golden、`CHANGELOG.md`。
- 测试：`internal/store/playlist_test.go`、`internal/tui/playlist_duplicate_test.go`。
