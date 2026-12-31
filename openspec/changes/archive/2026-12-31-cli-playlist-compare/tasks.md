# Tasks

## 1. 实现

- [x] 1.1 `cmd/music-tui/main.go`：`--playlist-diff` / `--against-playlist` / `--common` / `--only-in-target` 旗标、成对校验、修饰互斥校验、模式计数、冲突分支、`runPlaylistDiff`、帮助文本（Playlists 组）、`cliArgs` 字段与分发。
- [x] 1.2 `README.md`：歌单与收藏功能行补充选项说明。

## 2. 测试与验证

- [x] 2.1 `cmd/music-tui/main_test.go`：参数解析、帮助、互斥、默认源独有、`--common`、`--only-in-target`、favorites 大小写不敏感、不存在歌单退出 1、摘要行。
- [x] 2.2 全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
