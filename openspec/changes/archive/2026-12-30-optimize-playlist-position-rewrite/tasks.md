# Tasks: optimize-playlist-position-rewrite

## 1. Implementation

- [x] 1.1 Replace per-row rewrite in `MoveTrack` with swap updates (contiguous fast path) and full rewrite only when gaps exist.
- [x] 1.2 Replace per-row rewrite in `InsertTrackAt` with `position = position + 1` range shift (contiguous fast path) and gap-normalising rewrite fallback.
- [x] 1.3 Close position gaps in `RemoveTrackFromPlaylist` with a range decrement (`position - 1` for rows after the removed one).
- [x] 1.4 Remove the unused `rewritePositions` wrapper; keep `rewritePositionsFrom` for the legacy-gap fallback.

## 2. Verification

- [x] 2.1 Added `TestMoveTrackNormalizesPrefixGap` and `TestInsertTrackAtKeepsPrefixPositions`.
- [x] 2.2 Full gate suite: gofmt, go generate, build, vet, tests, race, golangci-lint (0 issues), `openspec validate --strict`.
- [x] 2.3 Benchmarks: `BenchmarkMoveTrack1000` ~4.2ms/14.2k allocs -> ~1.0ms/5.7k allocs; `BenchmarkInsertTrackAt1000` ~4.5ms/14.2k allocs -> ~3.7ms/5.8k allocs.
