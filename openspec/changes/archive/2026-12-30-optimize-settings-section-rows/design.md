# Design

- The section header has no inner styles; write it into a builder for
  TrueColor (`writeStyledOpen(overlay0)` + "── " + label + " " + fill +
  reset) and Ascii (plain), falling back to `ansiStyled` for other
  profiles.  Return the string (it is consumed by `renderScrollableOverlayLazy`
  row list as before).
