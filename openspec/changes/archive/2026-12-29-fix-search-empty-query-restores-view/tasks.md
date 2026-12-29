## 1. 修复搜索清空查询时的视图恢复

- [x] 1.1 `keys.go` `forwardToInput` 的搜索分支仅在查询非空时调用 `syncSearchLibraryView(true)`。
- [x] 1.2 验证：`gofmt -l cmd internal`、`go build ./...`、`go vet ./...`、`go test ./...`。

## 2. 测试

- [x] 2.1 新增测试：分组视图搜索中退格清空查询保持搜索态与平铺视图，`Esc` 后恢复分组视图与光标；下钻搜索中清空查询不提前恢复下钻，`Esc` 后恢复。
- [x] 2.2 运行 `go test -race $(go list ./... | grep -v internal/audio)`、`timeout 120 golangci-lint run ./...`。
