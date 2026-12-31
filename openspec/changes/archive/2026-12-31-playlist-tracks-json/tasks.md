# Tasks

## 1. 实现

- [x] 1.1 `cmd/music-tui/main.go`：`--playlist-tracks-json` 旗标、空白校验、模式计数、冲突分支、`runPlaylistTracksJSON`、帮助文本、`cliArgs` 字段与分发。
- [x] 1.2 `README.md`：歌单与收藏功能行补充选项说明。

## 2. 测试与验证

- [x] 2.1 `cmd/music-tui/main_test.go`：参数解析、帮助、互斥、JSON 输出（顺序、空歌单 `[]`、不存在歌单退出 1、favorites 大小写不敏感、未知格式 `Unknown`）。
- [x] 2.2 全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
