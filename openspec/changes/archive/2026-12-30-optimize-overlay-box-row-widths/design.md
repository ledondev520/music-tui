# Design

- Keep a `[64]int` width buffer; rows beyond 64 re-measure as before.
- Replace `blank := "  " + strings.Repeat(" ", w) + "  "` with inline
  `writeSpaces` calls around the blank rows.
