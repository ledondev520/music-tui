## 1. 实现

- [x] 1.1 `internal/library/search.go`: 导出搜索分词与匹配（`SearchToken`、`TokenizeSearch`、`MatchTrackQuery`），迁移 ASCII 快路径；`internal/tui/search.go` 薄封装委托。
- [x] 1.2 `cmd/music-tui/main.go`: `--search` / `--search-queue` 解析、冲突/空查询校验、帮助文本、`runSearchTracks`。
- [x] 1.3 `README.md`: 命令行选项与功能说明。

## 2. 测试与验证

- [x] 2.1 `internal/library/search_test.go`、`cmd/music-tui/main_test.go` 新增用例。
- [x] 2.2 全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
