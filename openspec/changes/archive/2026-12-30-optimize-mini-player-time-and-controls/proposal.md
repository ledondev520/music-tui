# Proposal: optimize-mini-player-time-and-controls

## Why

Allocation profiles of `BenchmarkViewNormal10K` show `fmt.Sprintf` as the top
remaining source: the mini player, mini lyrics and fullscreen player all build
the `mm:ss / mm:ss` time line with `fmt.Sprintf("%s / %s", ...)`, and the mini
player control bar formats the volume percentage with `fmt.Sprintf("%d%%")`.
`formatDuration` also allocates a small string per call, twice per track row
(to compute the width and to render the duration).

## What Changes

- Add `formatTimePair(pos, dur time.Duration) string` that writes
  `mm:ss / mm:ss` into one stack buffer, and use it in the mini player, mini
  lyrics and fullscreen player.
- Add `formatVolumePercent(v float64) string` writing the 0–100 percentage (or
  `100%+`) without `fmt.Sprintf`, used by the mini player control bar.
- Add `writeDuration(buf []byte, off int, d time.Duration) int` and
  `formatDuration` delegates to it; the track right-column text writes format
  and duration directly into one builder without an intermediate duration
  string.

## Impact

- Capability: TUI player panels.
- Pure implementation optimisation (`skip_specs: true`); golden snapshots
  must stay byte-identical.
