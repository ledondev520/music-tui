# Design

- The direct writer reproduces `writeStyled(&sb, text, surface0, true,
  icon, mqRow.Render(midW), fitWidthLeft(trackRightColText(t), rightW))`:
  TrueColor emits `writeStyledOpen(text, surface0, true)`, the icon, the
  marquee text plus right padding to `midW`, `writeRightColLeft` and a
  single reset; Ascii emits the plain pieces (no colour).
- Fallback when the profile is quantised, the marquee overflows
  (`textW > midW`), tabs/CRs appear in the text, or `rightW <= 0`.
- Equivalence test compares full `renderSharedTrackList` output against
  the legacy path would not be directly available; instead test the
  helper against the composed legacy string for profiles and data.
