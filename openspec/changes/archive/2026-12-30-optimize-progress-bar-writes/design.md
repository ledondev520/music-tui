# Design

- Inspect the model rendered by `progress.New(WithGradient("#89B4FA", "#CBA6F7"), WithoutPercentage())`:
  full char `█`, empty char `░`, gradient ramp between the two colors,
  `useRamp=true`, `scaleRamp=false`.  For each filled cell i in [0, fw):
  `p = i/(tw-1)` (or 0.5 when fw==1), color = rampColorA.BlendLuv(rampColorB, p)
  converted to hex, then emitted as a 24-bit foreground SGR around the glyph
  (termenv behavior per profile); empty cells: empty color.
- Implement `writeProgressBar(b *strings.Builder, width int, pct float64, full, empty rune, a, b colorful.Color)` matching that computation with pre-parsed stops and `writeStyled`-style direct SGR, or a `progressBarLine(width, pct)` helper that reads the existing model fields to stay config-compatible.
- Fall back to `ViewAs` for non-TrueColor profiles until equivalence verified.
