# Proposal: optimize-progress-bar-writes

## Why

The playback progress bar is rendered on every frame via
`bubbles/progress.Model.ViewAs`, which builds its bar by repeatedly
formatting `termenv.String(string(m.Full)).Foreground(...)` per filled cell
and `strings.Repeat` for the empty cells, allocating a fresh style and color
objects per character.  In `BenchmarkViewNormal10K` and
`BenchmarkViewFullscreen10K` the progress bar accounts for ~5–10% of
allocations and a visible slice of CPU.

## What Changes

- Add a direct progress bar writer (`progressBarLine`) that reproduces the
  same gradient/solid fill + empty cells + percentage-free layout using
  `gradientTextBg`-style color interpolation and `writeSpaces`/builder writes.
- Keep `bubbles/progress.Model` for `Update`/`FrameMsg` animation state, but
  read the model's configured colors and width to render the same bytes
  without per-cell allocations.

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`); golden snapshots
  must stay unchanged.
