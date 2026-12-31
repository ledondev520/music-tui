# Tasks

## 1. 实现

- [x] 1.1 `cmd/music-tui/main.go`：抽取同步核心返回统计；`--sync-json` 旗标、模式计数、冲突分支、`runSyncJSON`、帮助文本（Library 组）、`cliArgs` 字段与分发。
- [x] 1.2 `README.md`：功能行补充选项说明。

## 2. 验证

- [x] 2.1 `cmd/music-tui/main_test.go`：参数解析、帮助、互斥、空目录 JSON（added 0 等、error null）、新增文件后 added 计数、无效目录退出 1。
- [x] 2.2 全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
