# Design

- Resolve `profile := lipgloss.ColorProfile().Name()` once before the
  row loop in `renderLyricsScroll`.
- Route the mauve off-centre and default-distance rows through the new
  profile-taking helper `writeStyledCenteredLineProfile`;
  `writeStyledCenteredLineW` becomes a thin wrapper for other callers.
