# Design

- `writeMarqueeCentered`:
  - Build the raw line without padding: when `m.textW <= width`, the line is
    `m.text` with width `m.textW`; otherwise the line is
    `colSlice(m.loopBuf, m.offset, width)` with width `width` (colSlice
    always pads to `width`).
  - If the raw width > outerW or contains \t\r or the profile is quantised
    (not TrueColor/Ascii) or `fg` bold, delegate to building the line and
    `writeCenterLines` to preserve exact fallback semantics.  (All callers
    use non-bold fg colours.)
  - Compute `total := outerW - rawW`, `right := (total + 1) / 2`,
    `left := total - right` (matching writeCenterLines), write left spaces,
    the raw line, right spaces, with styling: TrueColor wraps the whole row
    in `writeStyledOpen(fg)` ... `\x1b[0m`; Ascii writes plain.
  - Verify that `centerLines(WriteCentered(text))` equals
    `writeMarqueeCentered`.
- Equivalence test in `marquee_writer_test.go` over profiles, widths and
  short/long marquee texts.
