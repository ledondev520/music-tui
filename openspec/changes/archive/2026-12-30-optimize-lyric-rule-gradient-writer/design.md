# Design

- `writeGradientRuleN(sb, n, stops []rgbStop)` mirrors the rune write loop
  of `writeGradientRunes` for repeated U+2500 glyphs: total width is `n`,
  each glyph is one column, colour at col = interpolate(stops, col/(n-1)).
- `writeActiveLyricLine`/`writeBrowseCursorLine` write the left and right
  rules into a scratch builder (`strings.Builder` grown to ~n*32) using the
  pre-selected stop slices (`lyricRuleStopsLeft`/`lyricRuleStopsRight`),
  then append that to the target builder.  This avoids `strings.Repeat` and
  `gradientText`'s arg parsing and per-call stop selection.
- Existing goldens (`fullscreen`) and lyric render tests verify the bytes.
