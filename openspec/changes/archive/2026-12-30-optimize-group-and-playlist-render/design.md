# Design

- Follow the existing in-place pattern: compute each cell's width once, emit
  `icon|name|count` segments with `writeSpaces` padding straight into the
  panel `strings.Builder`, and fall back to `fitWidth`/`ansiStyled` when a
  cell must be truncated or the colour profile is not TrueColor/Ascii.
- Rows with gradient decoration keep their existing implementation.
