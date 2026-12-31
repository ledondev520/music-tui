## 1. Implementation
- [x] 1.1 `cmd/music-tui/main.go`：`--shuffle-queue` flag/cliArgs/校验/`--dry-run`/help/dispatch、`runShuffleQueue` 与 `shuffleIDsWithRand`
- [x] 1.2 测试：`cmd/music-tui/main_shuffle_queue_test.go`（parse 矩阵、洗牌集合与长度、确定性 rand、空/单项、dry-run 不写库、模式冲突）；`main_test.go` help 列表新增 `--shuffle-queue`
- [x] 1.3 README Play queue 表新增行
## 2. Verification
- [x] 2.1 全套门禁（gofmt, go generate, build, vet, test, race, golangci-lint）
- [x] 2.2 CHANGELOG、openspec archive、validate --all --strict
