# Proposal: optimize-tracklist-row-writes

## Why

`BenchmarkViewNormal10K` still allocates ~390 times per frame. Profiles point
at the visible-row loop of `renderSharedTrackList`: every row concatenates
`icon + midPadded + rightPadded` into a temporary `line` string (an allocation
proportional to the row width) and then wraps it with `ansiStyled`, which
copies it into another builder. The selected row's marquee `Render` result is
also a fresh string even when it fits unchanged, and the header divider
allocates `strings.Repeat("─", innerW)` and a styled copy every frame.

## What Changes

- Write each track row into the panel `strings.Builder` directly with a
  `writeStyled(b, fg, bg, bold, parts...)` helper that emits the SGR prefix,
  writes each part without an intermediate concatenation, and emits the reset.
- In the marquee branches, skip `Render` when the marquee text already fits
  `midAvail` for a non-scrolling row.
- Cache the styled header divider and panel border glyphs by width (border
  edges are already cached; reuse that for the surface1 divider row).

## Impact

- Capability: TUI track-list rendering.
- Pure implementation optimisation (`skip_specs: true`); golden snapshots must
  stay byte-identical.
