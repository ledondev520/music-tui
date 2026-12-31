# Tasks

## 1. 实现

- [x] 1.1 `cmd/music-tui/main.go`：`--queue-tracks` / `--queue-json` 旗标、模式计数、冲突分支、`runQueueTracksList` / `runQueueJSON`、帮助文本、`cliArgs` 字段与分发。
- [x] 1.2 `README.md`：歌单与收藏功能行补充队列查看命令说明。

## 2. 测试与验证

- [x] 2.1 `cmd/music-tui/main_test.go`：参数解析、帮助、互斥、文本输出（含缺失跳过与空队列）、JSON 输出（顺序、缺失条目、空队列 `[]`）。
- [x] 2.2 全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
