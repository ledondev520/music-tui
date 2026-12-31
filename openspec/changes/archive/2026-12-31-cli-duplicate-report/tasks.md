# Tasks
- [x] 1.1 `internal/library`：新增 `DuplicateIdentity(tr Track) string` 与单测；`cmd/music-tui` 的 `dedupePlaylistTracks` 改用该函数。
- [x] 1.2 `cmd/music-tui/main.go`：`--duplicate-report` / `--duplicate-report-json` 旗标、`cliArgs`、互斥校验（计入 `modeCount`）、帮助文本（Library 组）、分发与 `runDuplicateReport` / `runDuplicateReportJSON`。
- [x] 1.3 `README.md`：命令行「曲库」表补充两行。
- [x] 2.1 `cmd/music-tui/main_test.go`：解析与互斥、无重复 `0 duplicate groups` / `[]`、MP3+FLAC 同曲目分组与 best_format、多组排序、JSON 字段；`TestHelpIsGroupedAndComplete` 补充。
- [x] 2.2 全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
