# Design

- Extract the rune loop of `gradientTextBg` into
  `writeGradientTextBg(sb *strings.Builder, s string, bold bool, bgHex string, colors ...string)`
  which returns false when it cannot take the fast path; `gradientTextBg`
  becomes `var b strings.Builder; if !writeGradientTextBg(&b, ...) { return s }; return b.String()`.
- `writeCenteredGradientText`: `core := strings.TrimSpace(text)`;
  `pad := avail - strWidth(core)`; write left spaces, `writeGradientTextBg`
  with default `gradientColors` and bold=true, then right spaces.  If
  `pad <= 0`, just write the gradient (matching `centeredGradientText`).
- Profiles other than TrueColor: `gradientTextBg` in Ascii still emits
  SGR?  Check: gradientTextBg emits ANSI unconditionally (not gated by
  profile) — so the writer must match that exactly; keep using the same
  path in all profiles.  (Verify against existing behavior.)
