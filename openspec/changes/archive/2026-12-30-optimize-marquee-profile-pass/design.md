# Design

- Split the profile check out of `writeMarqueeCentered` into
  `writeMarqueeCenteredProfile`; the original signature stays and calls
  it with `lipgloss.ColorProfile().Name()`.
- Direct builders pass their frame-level `profile` local.
