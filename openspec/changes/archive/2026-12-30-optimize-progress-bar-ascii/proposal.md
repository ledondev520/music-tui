# Proposal: optimize-progress-bar-ascii-as-ramp

## Why

`writeProgressBar` only fast-paths the TrueColor profile; under Ascii (the
Go test default and any terminal with colour disabled) `writePlaybackProgressBar`
still falls back to `bubbles/progress.Model.ViewAs`, which allocates a
`termenv.Style`, a `Profile.Color` and a `strings.Repeat` per cell on every
frame — ~14% of `BenchmarkViewNormal10K` allocations.

## What Changes

- Teach `writeProgressBar` the Ascii profile: in Ascii no SGR sequences are
  emitted at all, so the bar is `strings.Repeat` of the full and empty
  glyphs (pure run-length writes) with the same fill-width arithmetic.
- Extend the one-time probe in `writePlaybackProgressBar` to validate the
  Ascii path too; keep the model fallback for ANSI256/ANSI and any model
  whose configuration differs (solid fill, percentage, scaled ramp).
- Extend `progress_bar_test.go` with Ascii byte-equality tests against
  `progress.Model.ViewAs`.

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`); golden snapshots
  must stay unchanged.
