# Design

- Add `rowProfile := lipgloss.ColorProfile().Name()` before the row loop
  and replace the two `writeRowPlain(&sb, ...)` calls with
  `writeRowPlainProfile(&sb, rowProfile, ...)`.  The non-plain selected
  path already switches on profile via `writeSelectedMarqueeRow`, which
  resolves the profile itself; leave that path unchanged.
