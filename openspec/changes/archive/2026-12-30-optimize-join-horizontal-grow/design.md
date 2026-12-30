# Design

- During the measuring pass accumulate `bytes` = sum of `len(b)` across blocks
  and `padBudget` = sum over lines of `w - lw` (the visible-space padding
  written for missing width, note padding is plain spaces, 1 byte per column).
  Grow with `bytes + padBudget + height + total*height/8`, or simply
  `bytes + padBudget + height` (padding bytes = missing columns; because
  ANSI makes len(b) >> visible width, bytes dominates and fits without
  regrowth).  Must still guarantee no under-allocation when `w - lw` adds
  spaces: track `padBytes` exactly during measuring.
- Verify join_helpers_test.go and benchmarks.
