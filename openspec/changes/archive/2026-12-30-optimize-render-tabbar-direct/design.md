# Design

- In `renderTabBar`, replace the `writeStyled(&sb, mauve, "", true, ...)`
  calls on the TrueColor path with `writeStyledOpen(&sb, mauve, "", true)`
  + parts + `"\x1b[0m"` (same boundaries), and inactive tabs with
  `writeStyledOpen(&sb, overlay0, "", false)` + parts + reset.  Since `tc`
  is already known, this avoids `writeStyled`'s per-call profile switch.
