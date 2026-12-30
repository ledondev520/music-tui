# Design

- `writeActiveLyricLine(sb *strings.Builder, text string, w, maxTextW int)`:
  identical arithmetic to `renderActiveLyricLine`, but writes into `sb`
  (the existing pre-grown lyrics builder) and writes the intermediate
  pieces directly instead of `sb.String()`.
- `renderActiveLyricLine` becomes `var b strings.Builder; writeActiveLyricLine(&b, ...); return b.String()`.
- Same split for `writeBrowseCursorLine` / `renderBrowseCursorLine`.
- `renderLyricsScroll` calls the writer variants with its own builder and
  then `sb.WriteByte('\n')`.
- Existing golden snapshots and `lyric_render_path_test.go` verify the bytes.
