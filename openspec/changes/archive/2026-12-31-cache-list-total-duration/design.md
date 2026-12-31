# Design

- 本地：`LibraryState` 加 `filteredTotalDur time.Duration`、`totalDurDirty bool`。`applyFilter` 末尾调用 `a.recalcLocalTotalDur()` 直接遍历 `a.filteredIdxs` 累加 `a.tracks[idx].Duration`（O(n)，只在过滤变化时执行一次）。`localTotalDuration()` 若 `totalDurDirty` 则重算（兼容直接改 `a.tracks` 的测试路径：`rebuildTrackPos` 也置 `totalDurDirty = true`），返回 `filteredTotalDur`。（注意 `filteredIdxs` 在 `playlistPlayMsg` 路径被替换为歌单顺序时是歌单轨道索引，但本地 TotalDuration 仅在 Local tab 渲染时使用；若 `playlistPlayMsg` 改动 `filteredIdxs` 也置 dirty 并在需要时重算，保证不读旧值。）
- 歌单：`App` 加 `plTotalDur time.Duration`、`plTotalDurDirty bool`（放 `PlaylistState` 或直接 App 字段，与 `plTracks` 同处）。`playlistTotalDuration()` 惰性计算：遍历 `playlistViewLen()` / `playlistTrackAt(i)`（过滤时用 `plFiltered`）。`applyPlaylistFilter`、`playlistTracksLoadedMsg` 的 `plTracks` 赋值、`close/undo/shuffle/sort/move` 等直接写 `plTracks` 的位置统一调用 `a.recalcPlaylistTotalDur()`（或在 `plTracks` 改变后置 dirty；选直接重算一次 O(n) 最简单，其中 undo/shuffle 每次用户操作一次，不频繁）。
- 回调：
  ```go
  TotalDuration: a.localTotalDuration,
  TotalDuration: a.playlistTotalDuration,
  ```
- 验证：`BenchmarkViewNormal10K` 前后对比；cache 测试验证过滤变化、歌单加载、shuffle/sort/undo 后总时长正确。

## Verification

- 新增 `internal/tui/list_total_duration_cache_test.go`：applyFilter 改变过滤后本地总时长更新；播放歌单替换 filteredIdxs 后本地不崩溃且歌单总时长正确；歌单加载/过滤/随机重排/撤销后 `playlistTotalDuration()` 与逐首求和一致；空/零时长返回 0。
- `go test ./...`、race、golangci-lint、golden 全绿；基准记录。

## Results

- `BenchmarkViewNormal10K` (500ms, -benchmem): before 286–294µs/op 37.9KB/op 15 allocs/op (after round 384 regression) → after **84.4µs/op** 37.9KB/op 15 allocs/op (restored to the pre-384 level, ~3.4× faster than the uncached per-frame sum).
- Playlist total duration uses the same lazy cache keyed by the backing slice pointers/lengths (`plTracks`, `plFiltered`) so direct fixture assignments still recompute straight away while steady-state frames do no work.
