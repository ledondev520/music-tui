# Design

- Each helper uses a fixed stack array `var wbuf [128]int` plus a count; when
  the line count fits, the write pass reads `wbuf[i]` instead of calling
  `strWidth` again.  Longer inputs fall back to measuring again (no heap
  allocation).
- Widths are deterministic for a given string and colour profile, so reuse
  preserves bytes exactly.
