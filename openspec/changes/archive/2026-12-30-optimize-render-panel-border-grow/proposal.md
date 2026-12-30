# Proposal: optimize-render-panel-border-grow

## Why

Every rendered panel (track list, mini player, lyrics, fullscreen, add
panel) goes through `renderPanelBorder`, which pre-sizes its builder with
`(innerW+2)*rows*2 + len(content) + 64`.  With minimal content (e.g. the
add panel now at 21 allocs) the fixed `(innerW+2)*rows*2` over-reserves
roughly 3x the actual output bytes (~16.8KB allocated for content of
~3KB), increasing GC pressure.  Pre-sizing from the actual line widths
sum and content bytes is tighter.

## What Changes

- Compute the exact expected output size in `renderPanelBorder` from the
  measured line widths (already available in `widths`) plus border edge
  lengths, content bytes, and newlines, instead of the coarse
  `(innerW+2)*rows*2` estimate.

## Impact

- No user-visible change; byte-identical output.
- Pure implementation optimisation (`skip_specs: true`).
