# Proposal: optimize-marquee-centered-and-full-lyrics

## Why

`BenchmarkViewFullscreen10K` still allocates ~150 objects per frame for the
marquees and the fullscreen lyrics panel header:
- `Marquee.RenderCentered` builds a string with `strings.Repeat + text +
  strings.Repeat` (up to three allocations per call; called for title, meta,
  artist and album lines every frame in both the fullscreen player and mini
  player).
- `renderFullLyrics` concatenates the header with `+` and then
  `header + "\n" + lyricsContent`.

## What Changes

- Add `writeTextCentered(b *strings.Builder, text string, width int)` that
  writes the centred fitted text with `writeSpaces` into a caller builder, and
  an in-place `Marquee.WriteCentered(b, width)`. Keep `RenderCentered` as a
  wrapper for tests and other callers.
- Use `Marquee.WriteCentered` in `centeredGradientText` callers?  The mini
  player and full player title lines feed `centeredGradientText`, which trims
  and gradients the text; they only need the plain scrolling window.  Add
  `Marquee.CenteredText(width)` returning the text with centring padding —
  wait, gradientText ignores padding spaces because centeredGradientText
  trims.  So for gradient lines only the window text matters: use
  `m.TruncatedWindow(avail)` (Render without padding) when text overflows; if
  it fits, just `m.text`.  Keep `centeredGradientText` doing its own padding.
- Build `renderFullLyrics` content in one builder.

## Impact

- Capability: TUI marquee text and fullscreen lyrics panel.
- Pure implementation optimisation (`skip_specs: true`); golden snapshots
  must stay byte-identical.
