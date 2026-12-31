# Tasks

## 1. 修复

- [x] 1.1 恢复 `CHANGELOG.md` 的 Keep a Changelog 说明行，移回头部 8 条漂移条目到 `### Added`
- [x] 1.2 清理多余空行

## 2. 防回归

- [x] 2.1 `cmd/genkeys/main_test.go` 新增 CHANGELOG 结构校验测试

## 3. 验证

- [x] 3.1 全套门禁（gofmt/go generate/build/vet/test/race/golangci-lint）
- [x] 3.2 `openspec validate fix-changelog-structure --strict`
