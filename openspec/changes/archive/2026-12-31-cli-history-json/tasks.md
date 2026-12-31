# Tasks

## 1. 实现

- [x] 1.1 `cmd/music-tui/main.go`：`--history-json`、`--top-played-json`、校验、冲突分支、`runHistoryJSON`、`runTopPlayedJSON`、帮助文本、`cliArgs` 字段与分发。
- [x] 1.2 `README.md`：歌单与收藏功能行补充两个选项说明。

## 2. 测试与验证

- [x] 2.1 `cmd/music-tui/main_test.go`：参数解析、帮助、互斥、JSON 输出（含时间 null 分支与空库 `[]`）。
- [x] 2.2 全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
