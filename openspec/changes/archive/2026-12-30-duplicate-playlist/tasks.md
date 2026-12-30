## 1. 存储

- [x] 1.1 `internal/store/playlist.go`: `DuplicatePlaylist`（有效曲目、重名后缀、事务写入、错误回滚）。
- [x] 1.2 `internal/store/playlist_test.go`: 复制顺序/计数、重名后缀递增、未知 ID 报错、复制收藏、忽略缺失曲目、事务失败回滚。

## 2. TUI

- [x] 2.1 `keymap.go` / `i18n.go`: `playlist.duplicate` 与 `y` 绑定、中英文案。
- [x] 2.2 `actions_playlist.go`: `cmdDuplicatePlaylist`; `keys_playlist.go`: 列表层处理；过滤态与光标定位。

## 3. 测试与文档

- [x] 3.1 `playlist_duplicate_test.go`；刷新 golden 与 README；CHANGELOG。
- [x] 3.2 全套门禁；规格归档。
