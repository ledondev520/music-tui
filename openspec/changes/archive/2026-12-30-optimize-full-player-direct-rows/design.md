# Design

- Fast path requires TrueColor or Ascii, `w >= 6`, writable meta marquees
  for artist and album (`textW <= w-2`, non-empty text, no tabs/CRs) and
  controls fitting `w`.
- Rows: cover (`writeCenteredBlock` in `w`), blank, title centered in
  `w-2` plus one column padding each side, artist and album written by
  `writeMarqueeCentered(&content, m, w-2, w, colour)` (which appends the
  outer centring padding itself), blank, bar (`writeCenteredProgressBar`),
  time (`writeCenteredTimePair`), blank, controls (`writeControlParts`).
- The resulting block is already `w` columns wide, so `centerBlock(block,
  w, h)` performs only vertical centring, identical to the legacy path.
