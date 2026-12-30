# Design

- Out-of-range rows: replace `c, b := lyricColorForDistance(dist, false);
  writeCenterLines(&sb, "", w, c, b)` with `writeLyricLineCentered(&sb, "",
  w, dist, false)`; the helper handles the quantised fallback.
- Off-centre active line in browse mode ("mauve highlight, no deco"): the
  existing branch writes `writeCenterLines(&sb, text, w, mauve, true)`.
  Add a `writeStyledCenteredLine(sb, text, w, colour, bold)` helper (shared
  with `writeLyricLineCentered`) and call it here; for non-TrueColor/Ascii,
  tabs/CRs, or overflow it falls back to `writeCenterLines`.
