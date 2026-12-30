# Design

`renderPlaylistListLevel` resolves the colour profile once. For the `Ascii`
profile:
- skip `writeOpenFgBoldHex` before the favourites heart,
- skip `writeOpenFgHex` before the track-count column,
- write the row text directly and append `\n` without `ansiStyled`.

The `TrueColor` path is unchanged (single styled row with `\x1b[0m\n`), and
the quantised profiles (`ANSI256`, `ANSI`) keep the existing `ansiStyled`
fallback.

`legacyRenderPlaylistListLevel` in the equivalence test is updated to make
`fgColor*` profile-aware for `Ascii` (returns the plain string), so the
reference output matches the colourless contract. The golden fixture is
regenerated with the CLI's existing `-update-golden` flow; only the
playlist-list fixture changes.
