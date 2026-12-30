# Proposal: optimize-mini-player-composition

## Why

Allocation profiles of `BenchmarkViewNormal10K` show the mini player still
concatenates several intermediate strings per frame: the control bar joins
nine pieces with `+`, `centeredGradientText` pads with two `strings.Repeat`
calls plus two `+`, the title/lyric preview helpers allocate, and the mini
player's content stack still builds a bottom divider with `strings.Repeat`
instead of the cached divider row.

## What Changes

- Build the miniature control bar in one `strings.Builder` (pre-sized) with
  the same bytes.
- Rewrite `centeredGradientText` to emit the padding directly into a single
  builder around the gradient string where possible, or pre-size with a
  single allocation.
- Use `dividerRow(w-2, surface1)` for the mini player divider instead of
  `ansiStyled(strings.Repeat(...))`.
- Avoid the concatenation in the mini player title / lyric preview helpers
  where callers only need the plain text (e.g. `lyricsNoneText` is still
  used by tests; keep it but build without `+`).

## Impact

- Capability: TUI mini player rendering.
- Pure implementation optimisation (`skip_specs: true`); golden snapshots
  must stay byte-identical.
