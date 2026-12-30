# Proposal: optimize-playlist-move-sql

## Why

`MoveTrack` and `InsertTrackAt` load every track ID (and now position) in the
playlist into Go slices even though the common contiguous case only needs the
moved/inserted row and the count.  For a 1000-track playlist each call scans
1000 rows and allocates ~5.7k objects.

## What Changes

- Detect whether stored positions are contiguous 0..n-1 with one aggregate
  query (`COUNT`, `MIN`, `MAX`, `COUNT(DISTINCT position)`).
- `MoveTrack`: lookup the track's position and the target row's ID directly,
  then swap the two positions with indexed updates.
- `InsertTrackAt`: check membership, clamp the display index against the row
  count, shift positions with one range update, then insert.
- Playlists with legacy position gaps keep the existing ordered-row rewrite
  fallback so gaps are normalised as before.

## Impact

- No behaviour change; ordering, gap normalisation and no-op semantics stay
  identical.
- Pure implementation optimisation (`skip_specs: true`).
