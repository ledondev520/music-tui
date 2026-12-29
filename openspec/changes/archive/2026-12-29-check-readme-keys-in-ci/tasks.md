# Tasks

## 1. 实现

- [x] 1.1 `.github/workflows/ci.yml` 增加 go generate + git diff 校验步骤

## 2. 验证

- [x] 2.1 本地运行 `go generate ./...` 后 `git diff --exit-code` 无输出
- [x] 2.2 `openspec validate check-readme-keys-in-ci --strict`
