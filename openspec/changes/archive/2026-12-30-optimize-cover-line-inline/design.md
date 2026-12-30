# Design

- `writeCenteredBlock`: split on newlines, measure each line with
  `strWidth`; if any line exceeds `w` or contains \t\r, fall back to
  `writeCenterLines(sb, block, w, "", false)`.
- Otherwise the target width is `max(w, widest)`; for each line write
  `left = (target-lw)/2` spaces, the line, then `target - lw - left` spaces
  (ceil on the right, matching writeCenterLines).
- Because the cover is a uniform block (all lines have the same width), the
  fast path simply pads a constant number of spaces around each line.
- Verify with an equivalence test against centerLines over several widths
  and golden snapshots.
