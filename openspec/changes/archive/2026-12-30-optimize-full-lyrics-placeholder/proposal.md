# Proposal: optimize-full-lyrics-placeholder

## Why

`renderFullLyrics` builds its loading spinner and "no lyrics / hint" lines
with `ansiStyled(...)` per frame and then passes them to `centerBlock` /
`joinVerticalCenter`.  The shared `writeStyledText` helper now emits the
TrueColor/Ascii style segments directly; using it here removes the
`ansiStyled` allocations on the fullscreen lyrics placeholder path.

## What Changes

- Build the loading spinner and the no-lyrics placeholder lines through
  `styledRow` (backed by `writeStyledText`) in `renderFullLyrics`.

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).
