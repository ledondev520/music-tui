# Design

- TrueColor emits `writeStyledOpen(lavender, bold)` + iconWithSpace +
  `T("playlist_header")` + reset; Ascii emits the plain pieces.  If the
  collapsed status fits within `innerW`, append the gap spaces and status;
  otherwise fall back to the legacy clipped header string.
