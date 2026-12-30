# Proposal: optimize-lyric-centering-direct

## Why

`renderLyricsScroll` renders each visible plain lyric row (lines above and
below the active line) through `lyricLineCentered`, which calls
`centerLines(text, w, colour, bold)` — building a string via a temporary
builder, and `centerLines` itself allocates for styled TrueColor rows via
`ansiStyled` per line.  `BenchmarkLyricLineCentered_Frame` shows 20 allocs
and ~1.5KB per 20-row frame.  Since the lyric scroll panel already writes
into one pre-sized builder, the centred row can be appended directly.

## What Changes

- Add `writeLyricLineCentered(sb *strings.Builder, text string, w, dist int, isActive bool)` that looks up the colour/bold, then for TrueColor
  and Ascii single-line text fitting `w` writes left padding, styled text
  (`writeStyledOpen` + text + reset in TrueColor; plain in Ascii) and right
  padding straight into the caller's builder, matching
  `centerLines(text, w, colour, bold)`.  Other cases fall back to
  `writeCenterLines`.
- Use it in `renderLyricsScroll` for non-active, non-cursor lyric rows.

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).
