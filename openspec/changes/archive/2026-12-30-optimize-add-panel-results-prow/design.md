# Design

- Extract the body of `writeRowPlain` into a helper that takes the profile
  name as a string argument; `writeRowPlain` remains the public wrapper.
- `renderAddTrackResults` computes `profile := lipgloss.ColorProfile().Name()`
  before the loop and calls the helper for each selected/unselected row.
