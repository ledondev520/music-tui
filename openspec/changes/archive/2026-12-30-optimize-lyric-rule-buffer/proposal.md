# Proposal: optimize-lyric-rule-buffer

## Why

`renderActiveLyricLine`, `renderBrowseCursorLine` and `gradientTextBg` build
the gradient rules and full rows with small `Grow` estimates (or none): the
rule builder grows for every gradient rune, the row builder starts at `w`
bytes while each `─` rune carries ~40 bytes of SGR, so each frame reallocates
two to three times while rendering the active lyric row.  `BenchmarkViewFullscreen10K`
spends ~10% of its allocations inside `renderFullLyrics`/`renderLyricsScroll`.

## What Changes

- Pre-size the gradient rule builder to `len(s)*40` so the rule gradient is
  written in one allocation.
- Pre-size the row builders in `renderActiveLyricLine` and
  `renderBrowseCursorLine` to include the SGR bytes of both rules.

## Impact

- No user-visible change; byte-identical output.
- Pure implementation optimisation (`skip_specs: true`); golden snapshots
  unchanged.
