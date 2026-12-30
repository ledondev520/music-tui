# Proposal: optimize-line-width-reuse

## Why

CPU profiles of `BenchmarkViewNormal10K` attribute about half of the frame
time to `strWidth`. The layout helpers that measure whole blocks —
`joinVertical`, `joinHorizontalTop` (multi-line branch), `centerLines` and
`centerBlock` — measure every line in a first pass to find the widest line
and then measure the same lines again in the write pass. The normal view
re-measures the full body and mini-player blocks twice on every frame.

## What Changes

- Record the per-line widths gathered in the widest-line pass (bounded stack
  buffer, recompute only if the block is unexpectedly long) and reuse them in
  the write pass in all four helpers.

## Impact

- Capability: TUI layout helpers.
- Pure implementation optimisation (`skip_specs: true`); outputs stay
  byte-identical.
