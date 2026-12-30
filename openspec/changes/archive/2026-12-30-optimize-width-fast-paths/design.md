# Design

- Verify candidate runes exhaustively in width_test.go: extend
  `narrowSingleWidthRune` only when `strWidth(rs) == ansi.StringWidth(rs)`
  for the rune alone and adjacent to ASCII, keeping the existing test ranges
  passing.
- `joinHorizontalTop`: replace `make([]int, len(blocks))` and `make([]int,
  len(blocks))` with `var lineCountBuf [8]int` / `var nextStartBuf [8]int`
  backing slices when `len(blocks) <= 8` (fall back to make for larger).
