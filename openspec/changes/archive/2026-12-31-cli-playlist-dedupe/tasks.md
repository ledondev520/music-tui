# Tasks

## 1. 实现

- [x] 1.1 `internal/store/playlist.go`：`RewritePlaylistTracks`（删减重复项后按顺序重写）。
- [x] 1.2 `cmd/music-tui/main.go`：flag、校验计数、冲突分支、`runDedupePlaylist`、帮助文本。
- [x] 1.3 `README.md`：功能表补充命令行说明。

## 2. 测试与验证

- [x] 2.1 `cmd/music-tui/main_test.go`：解析/互斥/去重保序/无重复/`favorites`/缺失歌单。
- [x] 2.2 全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
