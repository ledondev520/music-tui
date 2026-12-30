# Design

- `sb.Grow(width * 4)` (wide UTF-8 clusters need up to 4 bytes per column;
  CJK 3 bytes; emoji up to 4).
- Replace `result := sb.String(); if col < width { result +=
  padRight("", width-col) }` with `if col < width { writeSpaces(&sb,
  width-col) }; return sb.String()`.  This matches the previous bytes
  (spaces only) and removes the extra allocation.
- Covered by existing marquee tests and `BenchmarkColSlice_*`.
