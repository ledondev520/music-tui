# Design

- Keep the selected row path using marquee `Render(midAvail)` (which needs
  the scrolled window) but build the line in a `strings.Builder` and apply
  the row style with `writeStyled` for the non-TrueColor fallback.
- The favourites icon prefix (`\x1b[1;38;2;…m`) is written directly with
  `writeOpenFgBoldHex`; it matches `fgColorBold` byte-for-byte in every profile.
- Count text: if `splitCountTemplate(T("playlist_track_count"))` succeeds,
  write right-aligned via `writeFitWidthLeftRow` into the row builder; else
  fall back to the existing formatted string.
- Compare against a legacy helper in a test to guarantee identical bytes.
