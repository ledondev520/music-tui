## 1. 实现

- [x] `internal/store/playlist.go`：新增 `rewritePositions(tx, playlistID, ids)`，内部预编译 `UPDATE playlist_tracks SET position = ? WHERE playlist_id = ? AND track_id = ?`，逐行执行。
- [x] `MoveTrack` 与 `InsertTrackAt` 复用该辅助函数，删除重复的逐行 `tx.Exec` 循环。
- [x] `internal/store/playlist_test.go`：新增带间隙位置下 MoveTrack/InsertTrackAt 结果仍规整为 0..n-1 的测试；新增 1000 首曲目基准 `BenchmarkMoveTrack1000` 与 `BenchmarkInsertTrackAt1000`。

## 2. 验证

- [x] `gofmt -l cmd internal` 无输出
- [x] `go vet ./...`、`go test ./...`、`go test -race $(go list ./... | grep -v internal/audio)`
- [x] `go test ./internal/store -run '^$' -bench 'MoveTrack|InsertTrackAt' -benchmem` 记录前后数据
- [x] `openspec validate optimize-playlist-position-rewrite --strict`
