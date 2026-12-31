# Tasks

## 1. 实现

- [x] 1.1 `cmd/music-tui/main.go`：`--queue-move` / `--to-index` / `--queue-reverse`、校验（成对出现、非负整数、空路径）、模式计数、冲突分支、`runQueueMove` / `runQueueReverse`、帮助文本（Play queue 组）、`cliArgs` 字段与分发。
- [x] 1.2 `README.md`：歌单与收藏功能行补充说明。

## 2. 测试与验证

- [x] 2.1 `cmd/music-tui/main_test.go`：参数解析、帮助、互斥、移动到首/中/尾与越界夹紧、未入队退出 1、反转与空队列。
- [x] 2.2 全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
