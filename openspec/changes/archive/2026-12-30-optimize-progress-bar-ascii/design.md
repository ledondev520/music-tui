# Design

- In Ascii profile `termenv.Style.String` returns the glyph unchanged, so
  `progress.Model.barView` reduces to `fw` full glyphs followed by `tw-fw`
  empty glyphs with the same `math.Round` fill arithmetic.
- Add an Ascii branch to `writeProgressBar` that writes the runs with
  `strings.Repeat` (2 allocations, or 0 for empty runs) instead of one
  `strings.Repeat`/`termenv` style per cell.
- The one-time probe in `writePlaybackProgressBar` compares the produced
  bytes against `m.ViewAs(0.5)` in the active profile — extend the profile
  guard to accept TrueColor and Ascii. ANSI256/ANSI keep falling back so
  colour quantisation stays identical.
