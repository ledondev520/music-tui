# Design

- In `renderPanelBorder` after computing `rows` and `edges`, sum
  `len(edges.left)+len(edges.right)` per row and the padded width
  `innerW` for each row, and add `len(content)` plus `rows+2` newlines;
  note ANSI bytes live inside `content`/edges.  Use that as `sb.Grow`.
- Since `widths[i]` is the visible width, the visible padding bytes are
  `innerW - widths[i]` (or `innerW` for empty trailing rows) plus the
  left/right edge byte lengths.
