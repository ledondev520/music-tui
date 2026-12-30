# Design

- `Marquee.Render(width)` (left aligned): if fits, padRight allocates `s +
  Repeat` (2 allocations when overflowing padding present). Add
  `writePadded(b, s, w)` helper? Use existing.
- `centeredGradientText(text, avail)`: text comes from RenderCentered(avail)
  which pads to avail; TrimSpace removes the padding; gradientText gradients
  the trimmed text; then padded again centrally.  If we instead pass the raw
  window text (no centring pads when it fits; scrolling window when it
  overflows), the trim is a no-op for normal titles, avoiding 3 allocations.
  Must confirm equivalence: when title fits, RenderCentered gives left pads +
  text + right pads; TrimSpace strips spaces both ends -> text (unless the
  title itself has leading/trailing spaces, TrimSpace also removes them either
  way).  When overflow, RenderCentered returns colSlice loopBuf window (width
  columns); TrimSpace may trim spaces inside window edges!  So keep exact
  behaviour: for overflow path, feed the same window through TrimSpace.  New
  helper `Marquee.FittedWindow(width) string`: if textW <= width return
  m.text (no padding); else return colSlice(m.loopBuf, m.offset, width).
  centeredGradientText(TrimSpace(window)) == centeredGradientText(TrimSpace(
  RenderCentered)) because trimming padding spaces around a centered fit
  leaves text, and for overflow path the window is identical.  Check edge:
  when width<tw and the window edges are spaces, TrimSpace strips both; same
  string either way since both paths use the same window.  Yes identical.
- Add `Marquee.WriteFitted(b, width)` for non-gradient lines (meta, artist,
  album) implementing RenderCentered into a builder.
- renderFullLyrics: single builder `hdr + "\n" + lyricsContent`, or build
  header via writeStyled into a builder.
