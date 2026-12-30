# Design

- Add a small helper `writeStyledText(sb, fg string, bold bool, s string)`
  that matches `sb.WriteString(ansiStyled(s, fg, "", bold))`:
  - if `fg == "" && !bold`: plain write.
  - TrueColor: `writeStyledOpen(sb, fg, "", bold)` + s + `"\x1b[0m"`.
  - Ascii: plain write.
  - else: `sb.WriteString(ansiStyled(s, fg, "", bold))`.
- Use `writeStyledText` for the lyric text in both decorated row writers
  and for the `" "+ic` browse-cursor marker in `writeBrowseCursorLine`.
- Equivalence is covered by existing lyric render tests and golden
  snapshots across profiles.
