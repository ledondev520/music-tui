# Proposal: optimize-playlist-position-rewrite

## Why

`BenchmarkMoveTrack1000` and `BenchmarkInsertTrackAt1000` take ~4ms each and
allocate ~11.5k objects for a 1000-track playlist move/insert.  Both call
`rewritePositions`, which rewrites every row's position with an individual
`UPDATE ... WHERE playlist_id = ? AND track_id = ?` even though only the
swapped/shifted range changed, and `MoveTrack`/`InsertTrackAt` return early
with `return nil` leaving the transaction uncommitted (rolling back) for a
no-op — fine but they still load every ID.

## What Changes

- Add a range-limited rewrite: `rewritePositionsFrom(tx, playlistID, ids,
  start)` updates only the positions from `start` onward; `MoveTrack` starts at
  `min(from,to)` and `InsertTrackAt` at `position` (after appending the new
  row via `INSERT OR IGNORE` at a position placeholder).  Removal can rewrite
  from the removed index.
- No user-visible behaviour change: positions after the operation are still
  0..n-1 with the same ordering.

## Impact

- Capability: playlist persistence.
- Pure implementation optimisation (`skip_specs: true`); store tests lock
  ordering and gap-removal semantics.
