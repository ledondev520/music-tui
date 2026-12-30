# Design

- In `renderStatusBar`'s loading branch, assemble `"  " + spinner +
  "  " + text` once in a local builder, then emit it directly for
  TrueColor (`writeStyledOpen` + row + reset) and Ascii (plain row);
  quantised profiles keep `ansiStyled`.
