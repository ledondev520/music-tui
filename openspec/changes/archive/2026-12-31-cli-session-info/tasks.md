# Tasks
- [x] 1.1 `cmd/music-tui/main.go`：`--session` / `--session-json` 旗标、`cliArgs` 字段、互斥校验（计入 `modeCount`）、帮助文本（History & stats 组）、分发、`sessionInfo` 结构与 `runSessionInfo` / `runSessionInfoJSON`。
- [x] 1.2 `README.md`：命令行「历史与统计」或「设置与数据」表补充两行。
- [x] 2.1 `cmd/music-tui/main_test.go`：解析与互斥、空会话（`Last track: -`、`Volume: -`、`Queue: 0 tracks`）、有会话（曲目标题、位置 `0:01:05`、`Was playing: yes`、音量）、会话曲目已删除（json null）、JSON 字段；`TestHelpIsGroupedAndComplete` 补充。
- [x] 2.2 全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
