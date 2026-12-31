# Tasks
- [x] 1.1 `cmd/music-tui/main.go`：`--completion <shell>` 旗标、`cliArgs` 字段、校验、模式互斥（计入 `modeCount`）、帮助文本（General 组）、在打开数据库前分发、`collectHelpFlags`（或用 `fs.VisitAll` 收集）、`completionScript` 与 `runCompletion`。
- [x] 1.2 `README.md`：命令行「通用」表补充 `--completion <shell>`。
- [x] 2.1 `cmd/music-tui/main_test.go`：解析与互斥、未知 shell 退出 2、空 shell 退出 2、三种 shell 脚本包含各自的注册语法与若干旗标（如 `--stats`、`--queue-json`）、脚本中出现的每个旗标都来自 `--help`；`TestHelpIsGroupedAndComplete` 补充。
- [x] 2.2 全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
