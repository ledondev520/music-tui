# Tasks

## 1. 移除

- [x] 1.1 删除 `cmd/playtest/`
- [x] 1.2 从 `.gitignore` 删除 `/playtest` 行
- [x] 1.3 检查全仓无残留引用

## 2. 验证

- [x] 2.1 `gofmt / go vet / go test ./... / go build ./...`
- [x] 2.2 `openspec validate remove-stale-playtest --strict`
