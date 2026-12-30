# Design

- `TrackListContext.TrackPtrAt func(pos int) *library.Track` is optional; the
  local context supplies it (indexing filteredIdxs → tracks), and callers
  without it keep using `TrackAt` which returns a value.
- `writeRowMid(b *strings.Builder, t *library.Track, w int)`:
  - Builds the middle text pieces (sanitised album, display artist, display
    title) without joining; width = sum of part widths + separators (3 cols
    per " · ").
  - If width > w: `writeSpaces(b, 0)` / call existing `fitWidth(rowMidText(t), w)`
    into the builder, preserving ellipsis behaviour.
  - Otherwise write album, " · ", artist, " · ", title and trailing spaces
    (writeSpaces) in place.
- `writeRightCol(b *strings.Builder, t *library.Track, w int)` writes
  format + ' ' + duration (via writeDuration into a stack buffer) and leading
  spaces when right-aligned (`fitWidthLeft` semantics: pad on the left for the
  right column, pad on the right for the add-tracks column? keep each call's
  existing alignment).
- Playing/selected gradient and marquee branches still produce strings and
  are written with writeStyled as before.
