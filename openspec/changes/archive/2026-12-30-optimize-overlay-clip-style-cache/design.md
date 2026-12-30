# Design

- In `renderScrollableOverlayLazy`, track `var clipStyle lipgloss.Style`
  and `clipStyleReady bool`; `clipRow(s)` returns s when it contains no
  \n\t\r and `strWidth(s) <= innerW`; otherwise initializes
  `clipStyle = lipgloss.NewStyle().MaxWidth(innerW)` once and calls
  `clipOverlayRow(s, innerW, clipStyle)`.
