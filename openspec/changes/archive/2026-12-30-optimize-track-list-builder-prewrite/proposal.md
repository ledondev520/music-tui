# Proposal: optimize-track-list-builder-prewrite

## Why

`renderSharedTrackList` builds every frame into a zero-value
`strings.Builder` with no initial capacity, so each of the many small
`WriteString` calls for rows, headers and separators pays for repeated
buffer growth (`strings.Builder.WriteString` is ~24% of allocations in
`BenchmarkViewNormal10K`).  Similarly the header/count strings and
`localTrackListCtx.HeaderTitle` are rebuilt per frame.

## What Changes

- Pre-grow the panel builder in `renderSharedTrackList` from `innerW` and
  `innerH` before writing header and rows.
- Cache the static local list header (title without drilldown) on first
  render, avoiding repeated `ansiStyled` allocation.

## Impact

- No user-visible change; byte-identical output.
- Pure implementation optimisation (`skip_specs: true`); golden snapshots
  unchanged.
