# Design

- Helper closure `styledChip(fg, bg string, bold bool, parts ...string)`:
  if `tc` and (fg|bg|bold): `writeStyledOpen(&sb, fg, bg, bold)` + parts +
  `"\x1b[0m"`; if `!tc` (Ascii): write parts only; this mirrors `writeStyled`
  exactly for TrueColor and Ascii.
