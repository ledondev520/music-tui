# Design

- Look up `colour, bold := lyricColourForDistance(dist, isActive)`; if
  profile is not TrueColor/Ascii, text contains tabs/CRs/newlines, or
  `strWidth(text) > w && w > 0`, call `writeCenterLines(sb, text, w,
  colour, bold)` and return.
- Otherwise `lw := strWidth(text)`, `target := max(w, lw)`, `left :=
  (target-lw)/2`, `right := target-lw-left`; write left spaces; if TrueColor
  and (colour != "" || bold): `writeStyledOpen` + text + reset; Ascii: plain
  text; write right spaces.
- Equivalence test compares against `centerLines(text, w, colour, bold)`
  across profiles, distances and widths.
