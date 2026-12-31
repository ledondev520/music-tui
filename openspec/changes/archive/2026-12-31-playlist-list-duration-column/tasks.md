## 1. 实现

- [x] 1.1 `internal/store/playlist.go`: `Playlist.TotalDuration` 与 `GetPlaylists` 聚合查询。
- [x] 1.2 `internal/tui/render_tab_playlist.go`、`render_cache.go`、`playlist_list_rows_test.go`: 右侧列时长后缀与列宽缓存。
- [x] 1.3 `README.md`: 功能表补充歌单列表总时长。

## 2. 测试与验证

- [x] 2.1 `internal/store/playlist_test.go`、`internal/tui/playlist_list_duration_test.go`。
- [x] 2.2 刷新 golden；全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
