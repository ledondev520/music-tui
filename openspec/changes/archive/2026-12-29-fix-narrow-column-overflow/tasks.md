## 1. 实现窄面板列收缩与文本截断

- [x] 1.1 `render.go` `truncate` 处理 `maxW <= 0` 返回空串（`maxW == 1` 仍为 `…`），更新 `truncate_test.go`。
- [x] 1.2 `renderSharedTrackList`、`renderAddTrackResults`、`renderGroupList` 在中间列最小 4 列仍超宽时收缩右侧列并截断右侧文本。
- [x] 1.3 歌单列表抽出共享列宽计算并在 `renderPlaylistListLevel` 与 `tickMarquees` 使用，右侧计数按列宽截断。
- [x] 1.4 验证：`gofmt -l cmd internal`、`go build ./...`、`go vet ./...`、`go test ./...`。

## 2. 测试与确认

- [x] 2.1 新增测试覆盖窄面板（内宽 8/12/16 等）下曲目列表、添加曲目面板、分组列表与歌单列表每行单行、不超内宽、右侧文本以 `…` 截断；正常宽度输出与既有测试不变。
- [x] 2.2 运行 `go test -race $(go list ./... | grep -v internal/audio)`、`timeout 120 golangci-lint run ./...`、golden 测试通过。
