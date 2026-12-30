# Design

- In `renderLyricsScroll`, compute `text := lines[idx].Text` and check
  `tw := strWidth(text)`: if `tw > w` call `truncate(text, w)` and
  recompute `tw` on the truncated string (rare overflow path); otherwise
  use `text` directly and pass `tw` to the row writers via new
  width-accepting variants (`writeActiveLyricLineW`, etc.) or a small
  struct.  To keep the diff tight, add optional width-aware helpers that
  take `textW` as a parameter and fall back to `strWidth` when 0.
