# Design

- `buildControls`: `var sb strings.Builder; sb.Grow(...)`, write prev, gaps,
  play, next, modeIcon, volIcon, space, volText, heartPart; return
  `centerLines(sb.String(), w, subtext1, false)`.  Output identical.
- `centeredGradientText`: compute `left := pad/2`, `right := pad-left`; if
  both zero return grad; else single builder `Grow(left+len(grad)+right)`
  write spaces via writeSpaces, grad, writeSpaces.
- Mini player divider: `dividerRow(w-2, surface1)`.
