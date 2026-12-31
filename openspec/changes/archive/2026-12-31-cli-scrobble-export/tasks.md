# Tasks
- [x] 1.1 `cmd/music-tui/main.go`：`--scrobble-export` / `--scrobble-export-json` 旗标、`cliArgs` 字段、互斥校验（计入 `modeCount`）、帮助文本（History & stats 组）、分发、`scrobbleEntries`、`runScrobbleExport` / `runScrobbleExportJSON`。
- [x] 1.2 `README.md`：命令行「历史与统计」表补充两行。
- [x] 2.1 `cmd/music-tui/main_test.go`：解析与互斥、空历史 `0 plays` / `[]`、时间升序与字段（含专辑空值）、JSON 字段；`TestHelpIsGroupedAndComplete` 补充。
- [x] 2.2 全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
