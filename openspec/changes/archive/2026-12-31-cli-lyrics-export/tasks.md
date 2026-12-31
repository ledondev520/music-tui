## 1. Implementation
- [x] 1.1 `cmd/music-tui/main.go`：`--lyrics-export` / `--lyrics-export-json` flag、cliArgs、校验、help、dispatch、`runLyricsExport`、`runLyricsExportJSON`、`formatLyricsTimestamp`、JSON 结构体
- [x] 1.2 测试：`cmd/music-tui/main_lyrics_export_test.go`（parse 矩阵、同步 `.lrc` 文本与 JSON、纯文本、无歌词、未知路径 1、空白 2、`--help` 含旗标）；`main_test.go` help 列表新增两项
- [x] 1.3 README Settings & data 表新增行
## 2. Verification
- [x] 2.1 全套门禁（gofmt, go generate, build, vet, test, race, golangci-lint）
- [x] 2.2 CHANGELOG、openspec archive、validate --all --strict
