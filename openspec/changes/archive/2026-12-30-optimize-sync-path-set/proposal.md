# Proposal: optimize-sync-path-set

## Why

`SyncDir` builds its own `existingPaths` set and stats every file, while
`PruneMissing` re-reads every stored path and scans `existingPaths` for each
one.  The store already has the path list from `AllTrackMtimes`; the prune pass
allocates a fresh per-path `toDelete` slice and 500-argument `IN` statements.

## What Changes

- Reuse the stored mtime map's keys for pruning decisions: when pruning, only
  fetch paths that are actually missing from the live set and delete them in
  one indexed loop using a prepared delete statement per batch.
- Pre-size the `existingPaths` map and `candidates` slice to the walked file
  count before the stat loop.

## Impact

- No user-visible change; deletion semantics and error reporting unchanged.
- Pure implementation optimisation (`skip_specs: true`).
