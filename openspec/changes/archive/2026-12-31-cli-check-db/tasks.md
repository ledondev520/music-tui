# Tasks
- [x] 1.1 `internal/store/db.go`：`IntegrityCheck() ([]string, error)` + `db_test.go` 测试（新库返回空消息；关闭底层连接或写入损坏页可跳过，至少验证 healthy 返回 nil）。
- [x] 1.2 `cmd/music-tui/main.go`：`--check-db` / `--check-db-json` 旗标、`cliArgs` 字段、互斥校验（计入 `modeCount`）、帮助文本（Settings & data 组）、分发、`runCheckDB` / `runCheckDBJSON`。
- [x] 1.3 `README.md`：命令行「设置与数据」表补充两行。
- [x] 2.1 `cmd/music-tui/main_test.go`：解析与互斥、健康库文本与 JSON 输出、摘要计数；`TestHelpIsGroupedAndComplete` 补充。
- [x] 2.2 全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
