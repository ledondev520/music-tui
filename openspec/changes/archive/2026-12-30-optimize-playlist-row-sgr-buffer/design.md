# Design

- `writeOpenFgHex`: `p := appendSGRColor(buf[:0], "38;2;", fgHex)` then
  append `'m'` and `b.Write(p)`.
- `writeOpenFgBoldHex`: prefix `"\x1b[1;"` + appendSGRColor with
  `"38;2;"`, then `'m'`.
