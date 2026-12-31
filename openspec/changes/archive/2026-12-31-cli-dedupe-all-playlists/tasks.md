# Tasks

## 1. 实现

- [x] 1.1 `cmd/music-tui/main.go`：抽取 `dedupePlaylistTracks` 辅助；`--dedupe-all-playlists` 旗标、模式计数、冲突分支、`runDedupeAllPlaylists`、帮助文本（Playlists 组）、`cliArgs` 字段与分发；`runDedupePlaylist` 改为复用辅助。
- [x] 1.2 `README.md`：歌单与收藏功能行补充选项说明。

## 2. 测试与验证

- [x] 2.1 `cmd/music-tui/main_test.go`：参数解析、帮助、互斥、多歌单去重与汇总、无重复歌单仍输出、保留最高音质语义一致。
- [x] 2.2 全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
