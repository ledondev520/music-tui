# Design

- Build the fallback row in one `strings.Builder` (reused per loop? needs
  string only transiently; write directly into `sb` instead: compute
  `mid` (still fitWidth string), then for TrueColor/Ascii write the
  optional style prefix, `iconCol`, `mid`, right column (via
  `writeFitWidthLeftRow` when countSimple), reset, newline; for quantised
  profiles keep building the plain line and call `ansiStyled`.
- Simpler: replace `fmt.Sprintf` with `writeFitWidthLeftRow` on a small
  builder and use `writeStyledText` to emit the styled line without the
  `+ "\n"` allocation.
