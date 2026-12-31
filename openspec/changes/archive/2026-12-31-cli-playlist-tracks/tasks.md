## 1. 实现

- [x] 1.1 `cmd/music-tui/main.go`: 新增 `--playlist-tracks` / `--playlist-add` / `--playlist-remove` / 可重复 `--track`，参数校验与冲突计数。
- [x] 1.2 `cmd/music-tui/main.go`: `runPlaylistTracks`、`runPlaylistAddTracks`、`runPlaylistRemoveTracks` 与共享曲目路径解析辅助；帮助文本。
- [x] 1.3 `README.md`: 功能表补充命令行说明。

## 2. 测试与验证

- [x] 2.1 `cmd/music-tui/main_test.go` 新增解析与运行用例。
- [x] 2.2 全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
