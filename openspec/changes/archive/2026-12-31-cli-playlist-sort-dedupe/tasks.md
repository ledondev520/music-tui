## 1. 实现

- [x] 1.1 `internal/store/playlist.go`: `DuplicatePlaylistNamed` 与 `DuplicatePlaylist` 委托。
- [x] 1.2 `cmd/music-tui/main.go`: `--sort-playlist`/`--sort-by`/`--copy-playlist`/`--copy-to` flag、校验、`runSortPlaylist`/`runCopyPlaylist`、帮助文本。
- [x] 1.3 `README.md`: 功能表补充命令行说明。

## 2. 测试与验证

- [x] 2.1 `cmd/music-tui/main_test.go`、`internal/store/playlist_test.go`。
- [x] 2.2 全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
