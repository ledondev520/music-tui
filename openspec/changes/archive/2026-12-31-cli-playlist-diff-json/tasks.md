## 1. Implementation
- [x] 1.1 `cmd/music-tui/main.go`：抽取 `computePlaylistDiff`、`runPlaylistDiff` 改为复用、新增 `runPlaylistDiffJSON`、flag/校验/dispatch/help
- [x] 1.2 测试：`cmd/music-tui/main_playlist_diff_json_test.go`（parse 矩阵、三模式 JSON 字段、空结果、favorites 规范名、缺失歌单 1、冲突 2）；`main_test.go` help 列表新增 `--playlist-diff-json`
- [x] 1.3 README Playlists 表新增行
## 2. Verification
- [x] 2.1 全套门禁（gofmt, go generate, build, vet, test, race, golangci-lint）
- [x] 2.2 CHANGELOG、openspec archive、validate --all --strict
