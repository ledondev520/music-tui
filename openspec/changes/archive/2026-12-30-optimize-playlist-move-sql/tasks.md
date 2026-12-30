# Tasks: optimize-playlist-move-sql

## 1. Implementation

- [x] 1.1 Add contiguous-position aggregate check and SQL fast paths for `MoveTrack` and `InsertTrackAt`.
- [x] 1.2 Keep gap-normalising fallback for legacy playlists.

## 2. Verification

- [x] 2.1 Store tests (including new multi-step/bounds and empty-playlist clamp tests) pass.
- [x] 2.2 Full gate suite passed (`golangci-lint` 0 issues). `BenchmarkMoveTrack1000` 1.0ms/5.7k allocs -> 0.44ms/117 allocs; `BenchmarkInsertTrackAt1000` 3.7ms/5.8k allocs -> 3.2ms/141 allocs.
