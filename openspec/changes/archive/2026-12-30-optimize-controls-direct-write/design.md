# Design

- Measure the control-bar parts without concatenating first, by summing
  `strWidth` of each segment (the `modeIcon`/`heartIcon` are styled with
  SGR escapes that count zero columns).
- If `width <= w` and no tabs/CRs are present, write the leading padding,
  then the parts in order, then the trailing padding, straight into one
  builder pre-grown to `w + 64`.
- The colour styling (`subtext1`) is applied by `writeStyled`/`writeStyledOpen`
  exactly as `writeCenterLines` does for TrueColor; in Ascii no SGR is
  emitted.  Other profiles fall back to `writeCenterLines` on the built
  string.
- Aggregating the parts into a slice and calling `writeCenterLines` once is
  another way to express the same result; the direct padding arithmetic is
  equivalent for single-line inputs and avoids the second builder entirely.
- The existing `buildControls` tests and golden snapshots cover the output.
