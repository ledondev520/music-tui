# Design

- Add `writeStyledOpen(b *strings.Builder, fg, bg string, bold bool) bool`
  that writes the SGR prefix in TrueColor (returns whether a wrap is active),
  so callers can wrap a whole line while writing inner styled segments.
  `writeStyled` is refactored to reuse it.
- Non-TrueColor profiles (ANSI256/ANSI) route through the existing
  `ansiStyled` string path so quantisation remains byte-identical; Ascii
  emits plain text.
- Tab bar: each tab is mark+body or inactive mark+body, followed by a space;
  active elements are mauve bold, inactive overlay0.  The final line is
  padded with plain spaces to `a.W` (matching `padRight(..., a.W)`).
