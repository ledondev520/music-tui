# Proposal: optimize-width-fast-paths

## Why

CPU profiles of `BenchmarkViewNormal10K` put ~44% of time in `strWidth`,
including ~12% in the `ansi.StringWidth` fallback triggered by glyphs
outside `narrowSingleWidthRune` (e.g. `❮`, `❯`, `✓`, `▌`, `•`, `…` are
covered, but symbols such as `↑`, `↓`, `♥`, `?`, `⏸` emoji variants and
combining marks are not).  Also `joinHorizontalTop` renames its per-block
slices each call.

## What Changes

- Extend the verified narrow single-width rune table with additional
  common UI glyphs (arrows, dingbats, geometric shapes) that pass exhaustive
  equivalence tests against `ansi.StringWidth`.
- Use stack buffers for the small per-block width/offset arrays in
  `joinHorizontalTop` when there are ≤ 8 blocks.

## Impact

- No user-visible change; byte-identical width measurements.
- Pure implementation optimisation (`skip_specs: true`).
