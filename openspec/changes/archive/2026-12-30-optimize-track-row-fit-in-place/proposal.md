# Proposal: optimize-track-row-fit-in-place

## Why

Allocation profiles of `BenchmarkViewNormal10K` now show the per-row cell
fitting as the biggest remaining cost: `fitWidth` and `fitWidthLeft` each
allocate a new string for every padded middle and right cell, and
`rowMidText` builds another string per row. That is two to three allocations
per visible row per frame even though the values are immediately written into
the row's `strings.Builder`.

## What Changes

- Extend `TrackListContext` with an offset-based track lookup so the shared
  track-list renderer can read `*library.Track` directly for the local tab
  and playlist tracks without copying the struct into a closure return.
- Write the middle cell (album · artist · title) and the right cell
  (format + duration) straight into the panel builder: measure the plain
  text to compute padding, then emit text and spaces in place with
  `writeSpaces`, falling back to the existing `fitWidth`/`fitWidthLeft` only
  when truncation is required.
- Apply the same in-place writes to the add-tracks results list.

## Impact

- Capability: TUI track-list rendering.
- Pure implementation optimisation (`skip_specs: true`); golden snapshots must
  stay byte-identical.
