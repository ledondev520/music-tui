# Proposal: optimize-normal-view-allocations

## Why

Allocation profiles of `BenchmarkViewNormal10K` still show per-frame cost in
the normal view layout: `localTrackListCtx` rebuilds a TrackListContext with
closures on every frame, `shortHints`/`activeScopes` allocate slices per
frame, `dropShortHints` copies hints again, `renderTabBar` builds its output
via a growing `strings.Builder` plus `strings.Repeat`, and the track-list
header concatenates all segments before calling `clipToWidth`.

## What Changes

- Cache the Local and Playlist `TrackListContext` values on `App` (the
  closures dereference `a` at call time, so one instance is valid for the
  App's lifetime).
- Reuse App scratch slices for `shortHints` and `dropShortHints` results.
- In `renderSharedTrackList`, when the plain header segments fit `innerW`,
  write them directly into the panel builder without intermediate
  concatenations and skip `clipToWidth`; otherwise keep the existing
  concatenation + clipping path.
- Size the tab bar builder to the known maximum width and write padding via
  the shared space block.

## Impact

- Capability: TUI normal view layout and key hints.
- Pure implementation optimisation (`skip_specs: true`); golden snapshots
  must stay byte-identical.
