# Design

- `gradientTextBg`: at the top, if `lipgloss.ColorProfile().Name() == "Ascii"`
  return the input unchanged. `writeGradientRule` writes `n` plain `─` runes
  in Ascii. `writeCenteredGradientText` already delegates to
  `writeGradientRunes`, which needs the same guard (or guard at the shared
  entry so all callers are plain).
- `renderCoverArt`: resolve the profile once. In Ascii, write the half-block
  glyph `▀` for each cell (or space when both pixels transparent) with no
  SGR; keep padding and line count identical.
- `App.coverProfile` or append profile name to the cached key checks in
  `getCoverArt` / placeholder cache so switching profile does not reuse a
  render from the other profile.

- `fgColor*` helpers return the plain string in Ascii: callers such as
  `writeRowPlainProfile`, the shared track-list playing-row assembly and
  the add-tracks checkmark then produce colourless rows, keeping the direct
  panel border path. Golden fixtures regenerated through the existing
  `-update-golden` flow now contain no SGR (previously the golden files
  captured the Ascii run with stray true-colour escapes).
