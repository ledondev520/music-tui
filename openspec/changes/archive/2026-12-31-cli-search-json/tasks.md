# Tasks

## 1. CLI 层

- [x] 1.1 `cmd/music-tui/main.go`：`--search-json` 旗标、`cliArgs` 字段、空查询校验、模式计数与冲突分支、帮助文本（Library 组 `--search-queue` 之后）、分发、`searchJSONTrack` 与 `runSearchJSON`。
- [x] 1.2 `README.md`：功能行补充 `--search-json <查询>`。

## 2. 验证

- [x] 2.1 `cmd/music-tui/main_test.go`：`TestParseArgsSearchJSON`（解析、帮助、空查询、与 `--search` / `--search-queue` / `--export-out` / `--stats` 互斥）、`TestRunSearchJSON`（与 `--search` 相同顺序、字段值含专辑与回退艺术家、无匹配 `[]`）；`TestHelpIsGroupedAndComplete` 旗标列表补充。
- [x] 2.2 全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
