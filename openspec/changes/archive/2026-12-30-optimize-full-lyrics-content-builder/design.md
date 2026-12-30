# Design

- Allocate one `content strings.Builder`, pre-grow to `innerW*innerH + 512`
  (the panel area plus a small ANSI overhead; the header is small).
- Write the header rows into it before rendering the body, then append the
  body (`content.WriteString(lyricsContent)`, preceded by a newline).
- Avoid the separate `hb` builder and `header` string entirely.
