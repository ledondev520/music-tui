# Proposal: optimize-add-playlist-overlay-rows

## Why

The add-to-playlist picker's `rowAt` builds every visible playlist row in
a fresh `strings.Builder` and calls `writeStyled` per row (two styled
segments), plus `strWidth(prefix)` on every row and `lipgloss.ColorProfile().Name()`
inside the loop.  The overlay can hoist the profile and prefix widths and
write the styled rows directly for TrueColor/Ascii.

## What Changes

- Hoist the profile name, cursor/blank prefix strings and their widths out
  of `rowAt` in `renderAddToPlaylistOverlay`.
- Write the selected/unselected row segments directly with
  `writeStyledOpen`/`writeSpaces`/reset for TrueColor (as now) and Ascii
  (plain), avoiding `writeStyled` helper overhead and per-row profile
  lookup.

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).
