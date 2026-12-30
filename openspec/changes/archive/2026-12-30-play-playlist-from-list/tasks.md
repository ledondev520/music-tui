## 1. 实现

- [x] 1.1 `internal/tui/keymap.go`: 新增 `actionPlaylistPlay` 动作与 `P` 绑定（仅 `playlist.list`）；`go generate` 更新 README 生成表。
- [x] 1.2 `internal/tui/keys_playlist.go`: `handlePlaylistListAction` 处理 `actionPlaylistPlay`（清过滤后调用 `cmdPlayPlaylist`）。
- [x] 1.3 `internal/tui/i18n.go`: `action_play_playlist` 中英文案。

## 2. 测试与文档

- [x] 2.1 新增 `internal/tui/playlist_play_test.go`（整单从头播放、清过滤、空歌单报错、键位与 README）。
- [x] 2.2 README、CHANGELOG、golden；全套门禁（gofmt、generate、build、vet、test、race、golangci-lint）；规格校验与归档。
