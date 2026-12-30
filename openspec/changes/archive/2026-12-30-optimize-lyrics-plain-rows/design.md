# Design

- `writeCenteredSingleLine` requires `w > 0`, no "\n\t\r" in the text, and
  profile TrueColor or Ascii.  Empty text writes `w` spaces.  Otherwise
  `line := truncate(text, w)` (which yields width <= w), `tw := strWidth(line)`,
  `left := (w - tw) / 2`, `right := w - tw - left`, left spaces, optional
  `writeStyledOpen(fg, "", false)` + line + reset (TrueColor), right spaces.
  This matches `writeCenterLines(sb, truncate(text, w), w, fg, false)`
  because writeCenterLines centres a single line with the same floor-left
  split and only styles in TrueColor.
- Covered by an equivalence test across profiles and a range of widths/
  texts, plus existing fullscreen-plain-lyrics golden.
