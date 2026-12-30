# Design

- Display width ≤ byte length holds for every rune (1-byte ASCII = width
  1, wider runes have more bytes than columns) and for zero-width escape
  sequences, so `len(line) <= a.W` is a safe skip condition.
- In `joinHorizontalTop` single-line path each block's line is the whole
  block, so its measured width equals its width: no padding to add.
