# Design

- Extend `narrowSingleWidthRune` with `r >= 0xF0000 && r <= 0xFFFFD` and
  `r >= 0x100000 && r <= 0x10FFFD`.
- Extend `width_test.go` exhaustive ranges with the supplementary private-use
  block; the test iterates runes in these ranges, so sample verification plus
  the full test run must stay green (run the full loop for these planes in a
  test-safe way).
