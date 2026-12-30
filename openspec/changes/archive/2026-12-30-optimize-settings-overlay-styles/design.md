# Design: optimize-settings-overlay-styles

- Labels and values are single-line strings built from plain text and padded
  labels.  `ansiStyled` already reproduces lipgloss' TrueColor SGR output.
- Selected rows are painted by lipgloss' outer `Background(surface0)` plus
  `Width(lineW)`.  A new helper `settingsRowLine(line string, lineW int, active bool)`
  emits the same bytes directly and falls back to
  `styleSettingsSelected.Width(lineW).Render(line)` for non-TrueColor profiles,
  tabs/CRs or lines wider than `lineW`.
- Space padding on active rows is painted with the row background; inactive
  rows leave padding unstyled.
- Equivalence is locked by a property test comparing direct output with the
  lipgloss styles across TrueColor/ANSI256/ANSI/Ascii profiles.
