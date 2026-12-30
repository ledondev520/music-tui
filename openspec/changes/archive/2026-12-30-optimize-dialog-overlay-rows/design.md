# Design

- `writeOverlayTitleRow(sb, profile, prefix, title, fg)` writes
  `writeStyledOpen(fg, "", true)` + prefix + title + reset in TrueColor, or
  prefix + title in Ascii; callers fall back to `ansiStyled` otherwise.
- Body rows: `writeStyled(&b, fg, "", false, "  ", text)` for TrueColor
  and Ascii (Ascii emits plain text, matching `ansiStyled`); quantised
  profiles keep `"  " + ansiStyled(...)` exactly.
