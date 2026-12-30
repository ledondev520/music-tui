# Design

- A lyric row at distance `dist` is centred in `w` columns with colour
  `lyricColourForDistance(dist, isActive)`; map the old style table to a
  `(fg, bold)` pair:
  - dist 0 active: mauve + bold; dist 0 inactive: mauve
  - dist 1-2: subtext1; 3-4: subtext0; 5-6: overlay2; 7-8: overlay1; 9+: overlay0
- `centerLines(text, w, fg, bold)` matches `Style.Foreground(fg).Bold(bold).
  Align(Center).Width(w).Render(text)` (already verified across profiles by
  `TestCenterLinesMatchesLipgloss`), including trimming/overflow fallback.
- `renderActiveLyricLine` mid text: `ansiStyled(text, mauve, "", true)`
  (single-line, already truncated by caller).
- `renderBrowseCursorLine`: `ansiStyled(lyric, text, "", true)` for mid text,
  `ansiStyled(" "+ic, overlay1, "", false)` for left decoration; the empty
  `styleLyricBrowseIcon.Render("")` contributes nothing and is dropped.
- Plain lyrics rows: `centerLines(text, w, subtext0, false)`.
