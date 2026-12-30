# Design

- `renderScrollableOverlayLazy` computes the visible window and scroll
  indicator first, then fills one `all` slice with clipped title rows,
  clipped visible body rows, and clipped hint rows (appending the indicator
  to the last one).  Behaviour matches the previous slice copies byte for
  byte.
- `footerHints` uses a new `footerScratch [8]keyHint` on `App`; footer
  scopes never exceed 4 hints plus the queue variant's 3.
- `renderFooterChips` calls `writeStyled` for each chip pair.  For TrueColor
  it keeps the existing open/close segmentation; for Ascii `writeStyled`
  writes parts directly with no SGR and no concatenated temporaries; for
  ANSI256/ANSI it falls back to the same `ansiStyled` join.
