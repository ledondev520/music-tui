# Design

- `measurePanelLinesInto(content, innerW, buf []int) ([]int, bool)` appends
  widths into `buf[:0]`; `renderPanelBorder` passes a stack array
  `var wbuf [64]int`; oversize panels still grow the slice through append.
- `clipToTerminalHeight(s, h)`: walk with `strings.IndexByte` counting lines;
  if the count fits return s; else cut at the offset of the h-th newline
  (matching `strings.Join(lines[:h], "\n")`).
- Caches:
  - `profileKey()` returns a small int for TrueColor/ANSI256/ANSI/Ascii.
  - `borderEdgeCache map[borderEdgeKey]borderEdges` with mutex.
  - `mauveBorderCache map[borderWidthKey]mauveBorderEdges`.
  - `dividerCache map[dividerKey]string` with colour stored as a small id.
