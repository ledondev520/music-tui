# Proposal: optimize-lyrics-plain-single-measure

## Why

`renderLyricsPlain` measures each visible lyric line twice on the fast
path: `truncate(text, w)` calls `strWidth(text)` first, then the row
writer computes `strWidth(line)` again for centring.  The same
single-measure pattern just applied to `renderLyricsScroll` fits here too.

## What Changes

- In `renderLyricsPlain`'s fast path, measure `text` once; only call
  `truncate` when the width exceeds `w` (then re-measure the truncated
  line), and centre with the known width.

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).
