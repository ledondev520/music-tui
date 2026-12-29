## 1. 实现计数列宽缓存计算

- [x] 1.1 `groups.go` 新增 `maxGroupTrackCount` 与 `digitsWidth`/`countTextWidth` 辅助，`rebuildGroups` 记录各视图最大分组曲目数。
- [x] 1.2 `renderGroupList` 用最大分组曲目数计算右侧计数列宽，异常模板回退原循环。
- [x] 1.3 验证：`gofmt -l cmd internal`、`go build ./...`、`go vet ./...`、`go test ./...`。

## 2. 测试与基准

- [x] 2.1 新增测试：`countTextWidth` 与 `strWidth(fmt.Sprintf(...))` 在 EN/ZH 与多组计数下一致；分组视图渲染在大分组下布局不变。
- [x] 2.2 新增 `BenchmarkRenderGroupList10K`，运行 `go test -race $(go list ./... | grep -v internal/audio)`、`timeout 120 golangci-lint run ./...`、基准并记录前后对比。
