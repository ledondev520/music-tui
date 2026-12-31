# Tasks

## 1. CLI 层

- [x] 1.1 `cmd/music-tui/main.go`：`--sort-by-field` 字符串旗标（可重复或单值；单值即可，重复取最后），`cliArgs` 字段，校验（字段属于 title/artist/album/format/year/duration；必须配合 `--history` / `--history-json` / `--top-played` / `--top-played-json` 之一），冲突分支，帮助文本（History & stats 组），比较器与稳定排序函数，`runHistory` / `runHistoryJSON` / `runTopPlayed` / `runTopPlayedJSON` 应用排序。
- [x] 1.2 `README.md`：功能行补充说明。

## 2. 验证

- [x] 2.1 `cmd/music-tui/main_test.go`：`TestParseArgsHistoryTopSort`（合法字段、重复取最后、非法字段、缺少主模式、与 `--history` 互斥的 `--top-played` 组合仍报错、与 `--sort-playlist` 同用报错）、`TestRunHistoryTopSort`（各字段稳定排序、JSON 同步顺序、导出 M3U 顺序、空排序默认不变）；`TestHelpIsGroupedAndComplete` 旗标列表补充。
- [x] 2.2 全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
