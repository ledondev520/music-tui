# Tasks

## 1. 实现

- [x] 1.1 运行 `go mod tidy`
- [x] 1.2 确认 diff 仅移除未使用依赖

## 2. 验证

- [x] 2.1 `go build ./... / go vet ./... / go test ./...`
- [x] 2.2 `openspec validate tidy-go-mod --strict`
