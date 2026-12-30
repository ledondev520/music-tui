# Design

- Replace the `strWidth(fmt.Sprintf(...))` loop body in
  `refreshPlListMaxColW` with a call to `countTextWidth(tmpl,
  pl.TrackCount)`, handling the `!ok` case with the previous sprintf-based
  width calculation.
- Verify the cached width matches the legacy width for both languages and
  counts across digit boundaries (0, 9, 10, 99, 100, 999, 1000).
