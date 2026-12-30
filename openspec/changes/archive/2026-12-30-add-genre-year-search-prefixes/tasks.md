## 1. 搜索解析与匹配

- [x] 1.1 `search.go` 新增 `g:` / `y:` 解析与匹配分支。
- [x] 1.2 `i18n.go` 更新搜索占位符与搜索快捷键描述前缀说明（中/英）；`go generate ./...` 回填 README。

## 2. 测试与规格

- [x] 2.1 扩展 `search_test.go`：`g:` / `y:` 匹配、大小写、`y:` 子串、未知前缀回退、空值前缀、跨调用方等价（selectTrackIndices / selectDrilldownIndices）。
- [x] 2.2 更新 `library-browsing` spec delta，刷新 README，新增行为测试通过。

## 3. 验证与归档

- [x] 3.1 gofmt、go generate、go vet、go test、-race、golangci-lint、openspec validate --all --strict。
- [x] 3.2 CHANGELOG [Unreleased] 条目，归档并 squash 提交。
