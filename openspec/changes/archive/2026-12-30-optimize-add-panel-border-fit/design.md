# Design

- Verify why `measurePanelLinesInto` fails on the add-panel content in the
  benchmark: likely one row (e.g. the search input View or footer chips)
  exceeds innerW or leaves an active style.  Adjust the panel assembly so
  every row is clipped to innerW and ends with a reset (the existing
  `clipToWidth`/`renderFooterChips` paths already reset).
