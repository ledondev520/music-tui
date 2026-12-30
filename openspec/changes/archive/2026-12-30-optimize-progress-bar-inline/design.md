# Design

- When the bar fits in outerW (the normal case: bar width barW <= outerW),
  centring is `left = (outerW - barW) / 2` spaces, the bar bytes, and
  `outerW - barW - left` trailing spaces — exactly what `writeCenterLines`
  computes for a single-line block narrower than w.
- When the active profile is Ascii or the progress fast path is active with a
  known width, `writePlaybackProgressBar` writes straight into the target
  builder; otherwise (ANSI256/ANSI or a non-standard progress model) write the
  model's ViewAs output into a small temporary builder and copy it between
  the padding runs.
- The fallback path keeps the existing `barW > outerW` behaviour by delegating
  to `centerLines(a.progressBarLine(barW, pct), outerW, "", false)`.
