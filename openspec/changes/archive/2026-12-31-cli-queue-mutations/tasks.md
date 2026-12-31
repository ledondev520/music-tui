# Tasks

## 1. 实现

- [x] 1.1 `cmd/music-tui/main.go`：`--queue-remove`（可重复）、`--queue-prune`、校验、模式计数、冲突分支、`runQueueRemove` / `runQueuePrune`、帮助文本（Play queue 组）、`cliArgs` 字段与分发。
- [x] 1.2 `README.md`：歌单与收藏功能行补充两个选项说明。

## 2. 测试与验证

- [x] 2.1 `cmd/music-tui/main_test.go`：参数解析、帮助、互斥、移除匹配/不存在路径/重复 ID、prune 悬空与无悬空、空队列写回 `[]`。
- [x] 2.2 全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
