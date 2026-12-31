# Tasks
- [x] 1.1 `cmd/music-tui/main.go`：`--limit` 旗标、`cliArgs` 字段、校验（仅配合四种模式、正数）、帮助文本（History & stats 组）、给四个 `run*` 传 limit 并在排序后截断（含导出）。
- [x] 1.2 `README.md`：命令行「历史与统计」表补充 `--limit`。
- [x] 2.1 `cmd/music-tui/main_test.go`：解析与互斥、最近播放 / 最常播放截断（文本、JSON、导出 M3U 均只含前 N 条）、与 `--sort-by-field` 组合先排序再截断、非法值退出 2。更新既有调用签名。
- [x] 2.2 全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
