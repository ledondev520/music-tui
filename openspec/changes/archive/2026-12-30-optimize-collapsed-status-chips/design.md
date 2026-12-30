# Design

- For TrueColor and Ascii, compute the variant first (the same width
  conditions), then build the result in a single `strings.Builder`:
  - mode icon: TrueColor `writeStyledOpen(mauve, bold)` + modeRune + reset;
    Ascii plain modeRune.
  - title: TrueColor `writeStyledOpen(blue, bold)` + title + reset; Ascii
    plain.
  - separator+artist: TrueColor `writeStyledOpen(overlay0)` + " · " +
    artist + reset; Ascii plain.
  - time: TrueColor `writeStyledOpen(overlay0)` + timeStr + reset; Ascii
    plain.
- The overflow-title case (title wider than avail) keeps the existing
  `mqTitle.Render` + `ansiStyled` + TrimRight path because its width
  depends on the rendered window.
