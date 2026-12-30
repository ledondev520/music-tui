# Proposal: optimize-marquee-fitted-ascii-fastpath

## Why

`FittedWindow` (called each frame for the player title gradient) and
`Render`/`RenderCentered`/`WriteCentered` fall into `colSlice`, which
iterates grapheme clusters with `ansi.FirstGraphemeCluster` for every
scrolling window.  When the doubled loop buffer is printable ASCII, the
window is simply the byte slice `buf[offset:offset+width]`, because
every ASCII byte is one column and one grapheme cluster.

## What Changes

- In `colSlice`, add a fast path when `s` is printable ASCII and
  `start+width <= len(s)`: return `s[start : start+width]` without the
  grapheme-cluster loop.

## Impact

- No user-visible change; byte-identical output (`skip_specs: true`).
- Scrolling ASCII titles/marquees avoid per-frame grapheme iteration.
