## 1. 库与存储

- [x] 1.1 `internal/library/m3u.go`: `ParseM3UReader` / `ParseM3U`；`m3u_test.go` 用例（注释空行、去重、相对路径、URL、缺失文件）。
- [x] 1.2 `internal/store/playlist.go`: `ImportPlaylist`（路径映射、去重、唯一命名、空命中、空名报错）；`playlist_test.go` 用例。

## 2. TUI

- [x] 2.1 `model.go` / `keys_playlist.go` / `actions_playlist.go` / `update.go` / `render_tab_playlist.go` / `layout.go`: 导入输入模式、`cmdImportPlaylist`、`playlistImportedMsg` 与状态提示。
- [x] 2.2 `keymap.go` / `i18n.go`: `playlist.import_m3u` 绑定 `b`、中英文案。

## 3. CLI

- [x] 3.1 `cmd/music-tui/main.go` / `main_test.go`: `--import-playlist` / `--import-name`、帮助、默认名称推导、错误退出码。

## 4. 测试与文档

- [x] 4.1 `internal/tui/playlist_import_test.go`；刷新 golden 与 README；CHANGELOG；规格 delta；全套门禁与归档。
