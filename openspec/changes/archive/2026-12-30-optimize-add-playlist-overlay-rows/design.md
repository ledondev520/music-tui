# Design

- Move `profile := lipgloss.ColorProfile().Name()`, `cursorPrefix := "  " +
  iconCursor() + " "` and `cursorPrefixW := strWidth(cursorPrefix)` above
  `rowAt`; the blank prefix "    " has width 4.
- Replace the switch inside `rowAt` with direct writes equivalent to the
  current `writeStyled` calls (same style markers and resets) so the output
  stays byte-identical for every profile.
