# Design

- Inspect `wrapText` in `internal/tui/render.go`; add an early return when
  `strWidth(s) <= maxW && !strings.ContainsAny(s, "\n\r\t")`: return
  `[]string{s}`.  Add a unit test asserting equivalence with the existing
  behaviour for short/long/ASCII/CJK strings.
