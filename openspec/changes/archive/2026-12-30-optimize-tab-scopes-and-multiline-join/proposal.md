# Proposal: optimize-tab-scopes-and-multiline-join

## Why

Allocation profiles of `BenchmarkViewNormal10K` show a handful of remaining
per-frame allocations in the normal view:
- `activeScopes` allocates a fresh slice for every key resolution and status
  bar hint lookup.
- `renderTabBar` concatenates `icon + sep + label` per tab every frame.
- `joinHorizontalTop` allocates a `[][]string` plus line slices in its
  multi-line branch (used to join the track list and the mini player).

## What Changes

- Return `activeScopes` slices from an App-owned scratch array (reset per
  call) since callers consume the slice immediately.
- Pre-resolve the two tab bodies once (their icons depend only on the active
  icon set and their labels on the active language) or build them without
  intermediate concatenation using a small stack buffer.
- Rewrite the multi-line branch of `joinHorizontalTop` to iterate blocks with
  newline scanning and a flat stack width buffer, like the vertical join
  helper, avoiding the per-block line slices.

## Impact

- Capability: TUI normal view layout.
- Pure implementation optimisation (`skip_specs: true`); golden snapshots
  must stay byte-identical.
