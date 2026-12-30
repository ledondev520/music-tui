## 1. 存储

- [x] 1.1 `db.go`: 迁移 v7 增加 `playlists.position`；`playlist.go`: `CreatePlaylist` 写 position、`GetPlaylists` 新排序、`MovePlaylist`。
- [x] 1.2 `playlist_test.go`: 迁移旧库顺序兼容、默认顺序、移动上下交换与边界、收藏不可移动、连续 position、持久化重载、新建追加末尾。

## 2. TUI

- [x] 2.1 `keymap.go` / `i18n.go`: 新动作、`J`/`K` 绑定与中英文案。
- [x] 2.2 `actions_playlist.go`: `cmdMovePlaylist`；`keys_playlist.go`: 列表层处理；`model.go` / `update.go`: 光标跟随被移动歌单；过滤态保持光标。

## 3. 测试与文档

- [x] 3.1 `playlist_list_reorder_test.go`；刷新 golden 与 README 生成键位表；CHANGELOG。
- [x] 3.2 全套门禁、规格归档。
