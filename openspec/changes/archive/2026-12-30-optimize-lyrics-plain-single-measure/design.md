# Design

- Replace `line := truncate(text, w); tw := strWidth(line)` with
  `tw := strWidth(text); line := text; if w > 0 && tw > w { line =
  truncate(text, w); tw = strWidth(line) }` in the fast path of
  `renderLyricsPlain`.
