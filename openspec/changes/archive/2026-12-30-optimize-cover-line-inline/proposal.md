# Proposal: optimize-cover-line-inline

## Why

`buildMiniPlayerContent` and `buildFullPlayerContent` centre the cover art
block with `centerLines(cover, w, "", false)`: the cover is already a fixed
width block, so `centerLines` allocates a builder, measures every line and
pads it to `w`.  The result is then passed through `joinVerticalCenter` and
`centerBlock`, copying the cover rows again.

## What Changes

- Add a `writeCenteredBlock(sb *strings.Builder, block string, w int)` helper
  that centres a multi-line block of equal-width lines within `w` columns
  (matching `centerLines(block, w, "", false)`), writing directly into the
  target builder when the block fits and falling back to `centerLines`
  otherwise.
- Use it for the cover rows in the mini player and fullscreen player.

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).
