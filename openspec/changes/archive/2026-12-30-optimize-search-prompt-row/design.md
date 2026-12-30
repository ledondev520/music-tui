# Design

- TrueColor: `writeStyledOpen(yellow, bold)` + iconSearch + ' ' + reset +
  `searchInput.View()`; Ascii: plain iconSearch + ' ' + view.  If the row
  width exceeds innerW, rebuild the legacy `ansiStyled` prompt string and
  call `clipToWidth`.
