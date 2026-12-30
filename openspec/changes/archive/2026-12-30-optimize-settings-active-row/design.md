# Design

- `settingsRowLine` TrueColor fast path: allocate one builder grown to
  `len(line)+lineW+32`; `writeStyledOpen(&b, "", surface0, false)`; write
  `line`; write `lineW - w` spaces; write reset `"\x1b[0m"`.
- Verify against the legacy `ansiStyled(line, "", surface0, false) +
  ansiStyled(strings.Repeat(" ", lineW-w), "", surface0, false)` output:
  legacy emits `\x1b[48;2;...m` + line + padding + `\x1b[0m` per segment —
  note the legacy appends the padding with its own open+reset, so the
  direct writer must emit the same segment boundaries (`line` segment and
  padding segment), not one merged segment.
