## 1. 存储

- [x] 1.1 `internal/store/playlist.go`: `ShufflePlaylistWithRand` / `ShufflePlaylist`；`playlist_test.go` 用例（排列保持、连续 position、边界与未知 ID）。

## 2. TUI

- [x] 2.1 `keymap.go` / `i18n.go`: `playlist.shuffle` 与 `S` 绑定、中英文案。
- [x] 2.2 `actions_playlist.go`: `cmdShufflePlaylist`；`context_playlist.go`: `actionPlaylistShuffle` 处理（过滤清除、光标复位、状态提示）。

## 3. 测试与文档

- [x] 3.1 `internal/tui/playlist_shuffle_test.go`；刷新 golden 与 README；CHANGELOG；README 功能表更新。
- [x] 3.2 全套门禁；规格归档。
