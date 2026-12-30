# Proposal: optimize-lyrics-blank-row-direct

## Why

In `renderLyricsScroll`, rows whose lyric index falls outside the loaded
lines (top/bottom padding) still call `writeCenterLines(&sb, "", w, c, b)`
— which scans and builds the centred blank row via a fallback path for
empty input — and in browse mode the off-centre playing line calls
`writeCenterLines(&sb, text, w, mauve, true)`.  Both rows can use the
existing direct lyric-row writer.

## What Changes

- Route the out-of-range blank rows through `writeLyricLineCentered(&sb, "",
  w, dist, false)` (empty text yields the same left/right padding and
  TrueColor styled empty segment) and the off-centre active line through
  `writeLyricLineCentered(&sb, text, w, dist, true)` when the profile is
  TrueColor/Ascii and the line fits; fall back otherwise via the helper.

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).
