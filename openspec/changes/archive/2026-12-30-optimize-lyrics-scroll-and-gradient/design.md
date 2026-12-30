# Design

- `writeCenterLines(b *strings.Builder, s string, w int, fg string, bold bool)`
  performs the same logic as centerLines but appends directly; `centerLines`
  wraps it.  Fallback cases (non-TrueColor profiles, tabs/CRs, lines wider
  than w) delegate to lipgloss and append the result.
- `gradientTextBg`: the existing default-palette comparison already checks the
  three colours; the `make` branch is only for custom palettes.  Why did the
  profile show 8k allocations at line 953? Because callers pass
  `gradientColors...` which matches... the slice header maybe different
  length equality works. Look: comparison requires len(colors)==len(gradientColors)
  and equal; should match. Need to check why alloc showed. Maybe from other
  callers passing custom gradientColors? We'll inspect first.
- Non-ASCII width: encode rune into `var rbuf [utf8.UTFMax]byte`,
  `n := utf8.EncodeRune(rbuf[:], r)` — actually `utf8.EncodeRune(p, r)` writes
  into p and returns n; call strWidth(rbuf[:n]).
