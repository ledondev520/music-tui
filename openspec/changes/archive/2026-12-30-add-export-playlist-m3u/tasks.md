## 1. 库与存储

- [x] 1.1 `internal/library/m3u.go`: `SanitizeFilename`、`WriteM3U`（EXTM3U/EXTINF/路径、换行替换、原子写）；`m3u_test.go`。
- [x] 1.2 `internal/store/playlist.go`: `GetPlaylistByName`；`playlist_test.go` 用例。

## 2. TUI

- [x] 2.1 `keymap.go` / `i18n.go`: `playlist.export_m3u` 与 `E` 绑定、中英文案；`model.go`: `playlistExportedMsg`；`update.go` 处理消息。
- [x] 2.2 `actions_playlist.go`: `cmdExportPlaylist`；`keys_playlist.go`: 列表层处理（含过滤态真实歌单）。

## 3. CLI

- [x] 3.1 `cmd/music-tui/main.go`: `-export-playlist` / `-export-out` 解析、帮助文案、打开数据库后执行导出并退出（不启动 TUI）；`main_test.go` 覆盖成功/未找到/缺参数/默认输出路径。

## 4. 测试与文档

- [x] 4.1 `internal/tui/playlist_export_test.go`；刷新 golden 与 README；CHANGELOG；规格 delta；全套门禁与归档。
