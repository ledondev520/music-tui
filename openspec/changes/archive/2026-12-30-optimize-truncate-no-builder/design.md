# Design

- In `truncate`, after the ASCII scan, return `s[:maxW-1] + "…"` instead
  of building via `strings.Builder`.  Same bytes, one allocation instead
  of builder setup.
