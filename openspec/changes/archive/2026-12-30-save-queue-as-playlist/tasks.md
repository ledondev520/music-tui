## 1. 存储

- [x] 1.1 `internal/store/playlist.go`: `uniquePlaylistName`（ImportPlaylist 复用）、`CreatePlaylistFromTrackIDs`；`playlist_test.go` 用例（顺序、缺失跳过、重名后缀、空名报错、空列表）。

## 2. TUI

- [x] 2.1 `keymap.go` / `i18n.go`: `queue.save_playlist` 与 `s` 绑定、中英文案。
- [x] 2.2 `queue.go`: `actionQueueSavePlaylist`、`cmdSaveQueuePlaylist`、`queueSavedMsg`；`update.go` 处理消息并显示状态提示。

## 3. 测试与文档

- [x] 3.1 `internal/tui/queue_save_playlist_test.go`（保存完整队列、过滤态保存全部、重名后缀、空队列提示、nil store 错误提示、键位与 README 表）；刷新 golden 与 README；CHANGELOG。
- [x] 3.2 全套门禁；规格归档。
