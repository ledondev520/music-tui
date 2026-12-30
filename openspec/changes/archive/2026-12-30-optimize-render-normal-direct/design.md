# Design

- Helper `blockLinesWidth(s string, w int) bool` returns true when s has no
  line wider or narrower than w.  In `renderUnclipped` after computing
  `tab`, `body`, `status`: if `topPad == 0 && blockLinesWidth(tab, a.W) &&
  blockLinesWidth(body, a.W) && blockLinesWidth(status, a.W)`, build one
  builder grown to `len(tab)+len(body)+len(status)+2`, write
  `tab`, `'\n'`, `body`, `'\n'`, `status`.  Since joinVerticalLeft pads
  lines to the widest line across all blocks and all lines are already
  `a.W` wide, the result is identical.
- Otherwise keep `strings.Repeat("\n", topPad) + joinVerticalLeft(tab, body,
  status)`.
