# Design

- `paths` is walked first so `total` is known; size `existingPaths` to `total`
  and `candidates` to `total`.
- `PruneMissing` keeps its public signature (it is also called directly by
  tests).  Inside, pre-size `toDelete` from the row count when available, and
  prepare the `DELETE FROM tracks WHERE path IN (...)` statement per batch
  instead of recompiling `strings.Repeat` placeholders for every batch of 500
  by building the placeholder list once per batch size (cache on the store).
- No SQL semantics change: same batch size, same cleanup of playlist_tracks
  and per-track settings.
