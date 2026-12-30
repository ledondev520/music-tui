# Design

- `renderLyricsScroll`: before the `for row := 0; row < h; row++` loop,
  `sb.Grow(h*(w+64) + 256)` (ANSI styling per row needs up to ~64 bytes of
  escape overhead; scrolling windows carry ~w visible bytes).
- `renderLyricsPlain`: same pre-grow, then `writeCenterLines(&sb, text, w,
  subtext0, false)` followed by `sb.WriteByte('\n')`, matching the old
  `centerLines(...) + "\n"` bytes exactly and trimming the trailing newline
  at the end as before.
- Existing golden snapshots (`fullscreen`, `fullscreen-plain-lyrics`) and
  `lyric_render_path_test.go` cover both paths byte-for-byte.
