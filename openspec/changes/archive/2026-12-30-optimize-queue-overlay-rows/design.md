# Design

- Row text: "  " + right-aligned 2-column number (if number has one digit:
  space + digit; otherwise decimal digits) + "  " + title · artist.  Then pad
  right to innerW.  Note fmt.Sprintf("%2d  %s", n, text) pads numbers narrower
  than 2 with a leading space and does not truncate wider numbers.
- Only build title · artist when the track exists (same fallback
  T("queue_missing_track")).
- For selected row: ansiStyled(padRight(row, innerW), text, surface0, true).
  In TrueColor emit via writeStyledOpen + parts + spaces + reset.  Careful:
  the original wraps the padded row in a single style covering number, text
  and padding spaces.  writeStyledOpen then number+text+spaces then reset
  produces identical bytes.
- Streaming: we can write the row directly into a per-row builder; simpler
  and still saves Sprintf+padRight.  For extra savings, write via one builder
  and ansiStyled; allocs per row: builder + styled = 2 vs 3 or 4 now.
