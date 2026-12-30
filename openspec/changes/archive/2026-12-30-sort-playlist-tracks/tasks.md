## 1. 存储

- [x] 1.1 `internal/store/playlist.go`: 新增 `ReorderPlaylist`；`playlist_test.go` 追加顺序持久化、未知/缺失/重复 ID 报错与空歌单用例。

## 2. TUI

- [x] 2.1 `internal/tui/state.go` / `actions_playlist.go` / `context_playlist.go`: `plSortOrder`、`cmdSortPlaylist`、`actionPlaylistSort` 处理与光标跟随。
- [x] 2.2 `internal/tui/keymap.go` / `keymap_display.go` / `i18n.go`: 动作 `playlist.sort` 绑定 `o`（仅 `playlist.tracks`）、README 生成分区更新、中英文案。

## 3. 测试与文档

- [x] 3.1 `internal/tui/playlist_sort_test.go`: 循环排序写回顺序、光标跟随、过滤清除、空歌单无操作、键位与 README；刷新 golden 与 README。
- [x] 3.2 规格校验、归档、CHANGELOG、全套门禁（gofmt、generate、build、vet、test、race、golangci-lint）。
