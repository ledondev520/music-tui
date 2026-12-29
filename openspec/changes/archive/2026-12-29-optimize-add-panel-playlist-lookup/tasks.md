## 1. 缓存歌单曲目 ID 集合

- [x] 1.1 `state.go` 增加缓存字段；实现 `playlistTrackSet` / `playlistHasTrack`。
- [x] 1.2 `renderAddTrackResults` 与 `handleAddTracksAction` 改用缓存查询。
- [x] 1.3 验证：`gofmt -l cmd internal`、`go build ./...`、`go vet ./...`、`go test ./...`。

## 2. 测试与基准

- [x] 2.1 新增测试：plTracks 被替换后缓存失效、addDelta 覆写语义、toggle 后 ✓ 不计错误；基准对比。
- [x] 2.2 运行 `go test -race $(go list ./... | grep -v internal/audio)`、`timeout 120 golangci-lint run ./...` 并记录基准。
