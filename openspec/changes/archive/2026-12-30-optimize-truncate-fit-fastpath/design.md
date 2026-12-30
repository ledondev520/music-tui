# Design

- Verify with tests that for printable ASCII inputs `truncate(s, maxW)`
  equals `ansi.Truncate(s, maxW, "…")` for widths 1..len(s)+2.
- Note `ansi.Truncate(s, maxW, "…")` reserves 1 column for the tail, so the
  cut keeps `maxW-1` columns and appends "…"; for maxW==1 the existing code
  returns "…" directly.
- Non-ASCII runes (CJK, emoji, combining marks) keep the ansi.Truncate path.
- Add `truncate_ascii_test.go` for the equivalence across widths.
