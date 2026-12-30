# Design

- TrueColor: `writeStyledOpen(lavender, bold)` + iconWithSpace(icon) +
  T("library_title") + " · " + viewLabel + reset, then
  `writeStyledOpen(overlay0, false)` + "  " + count template (formatted
  with writeIntBytes) + reset.  Ascii emits plain pieces.
- When the collapsed play status is shown and fits, append the gap spaces
  and status; otherwise fall back to the legacy clipped string.
