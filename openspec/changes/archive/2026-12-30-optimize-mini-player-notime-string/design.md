# Design

- `writeCenteredTimePair`: format into a `[40]byte` stack buffer via
  `writeDuration` (same layout as `formatTimePair`: "mm:ss / mm:ss");
  measure its width with `strWidth` on the slice (ASCII); compute
  `target := max(w, tw)`, `left := (target - tw) / 2`,
  `right := target - tw - left`; write left spaces, the styled time text
  (TrueColor `writeStyledOpen`/reset for non-empty fg, Ascii plain, other
  profiles fall back to `writeCenterLines` on the string), right spaces.
- The time pair is never empty, so empty-text fallback is unnecessary.
- Equivalence test compares against `centerLines(formatTimePair(...), w, fg, false)`
  for profiles and widths; golden snapshots cover all three player layouts.
