## 1. Implementation
- [x] 1.1 `cmd/music-tui/main.go`：新增 `--prune-missing` flag、cliArgs 字段、校验（modeCount、dry-run 支持）、help（Library 组）、dispatch 与 `runPruneMissing`
- [x] 1.2 测试：`cmd/music-tui/main_prune_missing_test.go`（parse 矩阵、删除缺失曲目并清理歌单/历史/统计/歌词偏移、全在时 0、空库、dry-run 不改库、模式冲突）；`main_test.go` help flag 列表新增 `--prune-missing`
- [x] 1.3 README Library 表新增行
## 2. Verification
- [x] 2.1 全套门禁（gofmt, go generate, build, vet, test, race, golangci-lint）
- [x] 2.2 CHANGELOG、openspec archive、validate --all --strict
