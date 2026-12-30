# Design

- Replace `sb.WriteString(strings.Repeat(" ", n))` with `writeSpaces(&sb, n)`
  in `writeCenterLines`, `joinVertical`, `centerBlock` and
  `centerEmptyLines`.
- `Marquee.RenderCentered`: write left padding, text, right padding into one
  `strings.Builder.Grow` buffer instead of concatenating three strings.
- `render_lyrics.go` active/cursor/decor lines: write repeated spaces and the
  rule text into the existing builder rather than concatenating intermediates.
- Equivalence tests cover all colour profiles for affected helpers.
