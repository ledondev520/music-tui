# Design

- `writeStyledOpen` assembles `"\x1b["`, optional `1;`, optional fg
  `(38;2;r;g;b)`, optional `;` separator and bg `(48;2;r;g;b)`, then
  `m` in a `[]byte` stack buffer, writing the whole prefix with one
  `b.Write` call.
- The existing `writeHexColor` keeps its behaviour for other callers.
